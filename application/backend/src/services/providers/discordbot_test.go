package providers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func inviteDB(t *testing.T, expiry *time.Time) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "invite.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.Exec(`CREATE TABLE services (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE)`).Error; err != nil {
		t.Fatalf("create services: %v", err)
	}
	if err := db.AutoMigrate(&ServiceConnection{}); err != nil {
		t.Fatalf("migrate connections: %v", err)
	}
	if err := db.Exec(`INSERT INTO services (id, name) VALUES (1, 'Discord')`).Error; err != nil {
		t.Fatalf("seed Discord service: %v", err)
	}
	connection := ServiceConnection{
		UserID: 7, ServiceID: 1, ExternalAccountID: "1",
		AccountName: "alice", AccessToken: "discord-user-token", TokenExpiresAt: expiry,
	}
	if err := db.Create(&connection).Error; err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	return db
}

func inviteRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", "7"); c.Next() })
	router.GET("/invite", DiscordBotInvite(db))
	return router
}

func TestDiscordBotInvite(t *testing.T) {
	t.Setenv("DISCORD_ID", "123456789012345678")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/@me/guilds" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer discord-user-token" {
			t.Errorf("authorization = %q", got)
		}
		_, _ = w.Write([]byte(`[
			{"id":"555","name":"My Server","permissions":"8"},
			{"id":"777","name":"No Access","permissions":"0"}
		]`))
	}))
	defer server.Close()
	t.Setenv("DISCORD_API_URL", server.URL)

	rec := httptest.NewRecorder()
	inviteRouter(inviteDB(t, nil)).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/invite", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var response inviteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	parsed, err := url.Parse(response.URL)
	if err != nil {
		t.Fatalf("parse invite url: %v", err)
	}
	query := parsed.Query()
	if parsed.Host != "discord.com" || parsed.Path != "/oauth2/authorize" {
		t.Fatalf("unexpected invite url: %s", response.URL)
	}
	if query.Get("client_id") != "123456789012345678" || query.Get("scope") != "bot" {
		t.Fatalf("unexpected client id or scope: %s", response.URL)
	}
	if query.Get("permissions") != strconv.FormatInt(botPermissions, 10) {
		t.Fatalf("permissions = %q, want %d", query.Get("permissions"), botPermissions)
	}
	if query.Get("redirect_uri") != "" {
		t.Fatalf("bot invite must not carry a redirect_uri: %s", response.URL)
	}
	if query.Get("guild_id") != "" {
		t.Fatalf("unexpected preselected guild: %s", response.URL)
	}
	if len(response.Guilds) != 1 || response.Guilds[0].ID != "555" || response.Guilds[0].Name != "My Server" {
		t.Fatalf("unexpected guilds: %+v", response.Guilds)
	}
	if strings.Contains(rec.Body.String(), "discord-user-token") {
		t.Fatal("user token leaked in the response")
	}
}

func TestDiscordBotInvitePreselectsGuild(t *testing.T) {
	t.Setenv("DISCORD_ID", "123456789012345678")
	t.Setenv("DISCORD_API_URL", "http://127.0.0.1:1")

	// A failing Discord API must not prevent building the invite URL: the
	// guild list is optional, the URL itself uses only server configuration.
	rec := httptest.NewRecorder()
	inviteRouter(inviteDB(t, nil)).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/invite?guild_id=555", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response inviteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	query, err := url.Parse(response.URL)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if query.Query().Get("guild_id") != "555" || query.Query().Get("disable_guild_select") != "true" {
		t.Fatalf("guild was not preselected: %s", response.URL)
	}
}

func TestDiscordBotInviteErrors(t *testing.T) {
	t.Run("invalid guild id", func(t *testing.T) {
		t.Setenv("DISCORD_ID", "123")
		rec := httptest.NewRecorder()
		inviteRouter(inviteDB(t, nil)).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/invite?guild_id=../evil", nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("expired token asks for reauthorization", func(t *testing.T) {
		t.Setenv("DISCORD_ID", "123")
		expired := time.Now().Add(-time.Hour)
		rec := httptest.NewRecorder()
		inviteRouter(inviteDB(t, &expired)).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/invite", nil))
		if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "reauthorize") {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("missing client id", func(t *testing.T) {
		t.Setenv("DISCORD_ID", "")
		rec := httptest.NewRecorder()
		inviteRouter(inviteDB(t, nil)).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/invite", nil))
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
	})
}

func TestDiscordCallbackHandlesBotInviteReturn(t *testing.T) {
	t.Setenv("FRONTEND_ORIGIN", "http://localhost:5173")
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/callback", DiscordOAuthCallback(nil))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/callback?guild_id=555&permissions=15360", nil))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	location := rec.Header().Get("Location")
	if !strings.Contains(location, "source=discord-bot") || !strings.Contains(location, "guild_id=555") {
		t.Fatalf("redirect = %q", location)
	}
}

func TestDiscordBotInviteCodeGrant(t *testing.T) {
	t.Setenv("DISCORD_ID", "123456789012345678")
	t.Setenv("DISCORD_REDIRECT_URL", "http://localhost:8080/providers/oauth/discord/callback")
	t.Setenv("DISCORD_BOT_TOKEN", "bot-token")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth2/applications/@me":
			_, _ = w.Write([]byte(`{"bot_require_code_grant":true,"bot_public":true}`))
		case "/users/@me/guilds":
			_, _ = w.Write([]byte(`[]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	t.Setenv("DISCORD_API_URL", server.URL)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sessions.Sessions("test", cookie.NewStore([]byte("test-secret"))))
	router.Use(func(c *gin.Context) { c.Set("user_id", "7"); c.Next() })
	router.GET("/invite", DiscordBotInvite(inviteDB(t, nil)))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/invite", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var response inviteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	parsed, err := url.Parse(response.URL)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	query := parsed.Query()
	if query.Get("response_type") != "code" || query.Get("scope") != "bot" {
		t.Fatalf("unexpected code grant URL: %s", response.URL)
	}
	if query.Get("redirect_uri") != "http://localhost:8080/providers/oauth/discord/callback" {
		t.Fatalf("redirect_uri = %q", query.Get("redirect_uri"))
	}
	if query.Get("state") == "" {
		t.Fatalf("missing state: %s", response.URL)
	}
}

func TestDiscordCallbackBotInviteCodeGrant(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"exchange-token","token_type":"Bearer","expires_in":604800}`))
	}))
	defer server.Close()

	oldAuth, oldToken := discordEndpoint.AuthURL, discordEndpoint.TokenURL
	discordEndpoint.AuthURL = server.URL + "/authorize"
	discordEndpoint.TokenURL = server.URL + "/token"
	t.Cleanup(func() {
		discordEndpoint.AuthURL, discordEndpoint.TokenURL = oldAuth, oldToken
	})

	t.Setenv("DISCORD_ID", "id")
	t.Setenv("DISCORD_SECRET", "secret")
	t.Setenv("DISCORD_REDIRECT_URL", "http://localhost:8080/providers/oauth/discord/callback")
	t.Setenv("FRONTEND_ORIGIN", "http://localhost:5173")

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(sessions.Sessions("test", cookie.NewStore([]byte("test-secret"))))
	router.Use(func(c *gin.Context) {
		session := sessions.Default(c)
		session.Set("state", "abc")
		session.Set("user_id", "7")
		session.Set("bot_invite", true)
		_ = session.Save()
		c.Next()
	})
	router.GET("/callback", DiscordOAuthCallback(nil))

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/callback?code=abc&state=abc&guild_id=555", nil))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	location := rec.Header().Get("Location")
	if !strings.Contains(location, "source=discord-bot") || !strings.Contains(location, "guild_id=555") {
		t.Fatalf("redirect = %q", location)
	}
}
