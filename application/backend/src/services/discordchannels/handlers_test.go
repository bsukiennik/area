package discordchannels

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/services"
	"main.go/services/providers"
)

type fakeResolver struct {
	guildID int64
	id      int64
	name    string
	err     error
}

func (f fakeResolver) Channel(_ context.Context, channelID string) (int64, int64, string, error) {
	if f.err != nil {
		return 0, 0, "", f.err
	}
	return f.guildID, f.id, f.name, nil
}

func channelsDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "channels.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&services.Service{}, &providers.ServiceConnection{}, &Subscription{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func channelConnection(t *testing.T, db *gorm.DB, userID uint, expiry *time.Time) providers.ServiceConnection {
	t.Helper()
	service := services.Service{Name: "Discord"}
	if err := db.Create(&service).Error; err != nil {
		t.Fatalf("seed service: %v", err)
	}
	connection := providers.ServiceConnection{
		UserID: userID, ServiceID: service.ID, ExternalAccountID: "1",
		AccountName: "alice", AccessToken: "discord-token", TokenExpiresAt: expiry,
	}
	if err := db.Create(&connection).Error; err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	return connection
}

func channelsRouter(db *gorm.DB, userID string, resolver ChannelResolver) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", userID); c.Next() })
	router.GET("/services/discord/channels", List(db))
	router.POST("/services/discord/channels", CreateChannel(db, resolver))
	router.DELETE("/services/discord/channels/:channel_id", DeleteChannel(db))
	return router
}

func TestChannelAllowlistLifecycle(t *testing.T) {
	db := channelsDB(t)
	connection := channelConnection(t, db, 7, nil)
	resolver := fakeResolver{guildID: 555, id: 123, name: "general"}
	router := channelsRouter(db, "7", resolver)

	req := httptest.NewRequest(http.MethodPost, "/services/discord/channels",
		strings.NewReader(`{"channel_id":"123"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var created Subscription
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.ChannelID != 123 || created.GuildID != 555 || created.ChannelName != "general" {
		t.Fatalf("unexpected subscription: %+v", created)
	}

	// Posting again is idempotent: one row per connection and channel.
	req = httptest.NewRequest(http.MethodPost, "/services/discord/channels",
		strings.NewReader(`{"channel_id":"123"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("duplicate POST status = %d", rec.Code)
	}
	var count int64
	db.Model(&Subscription{}).Count(&count)
	if count != 1 {
		t.Fatalf("subscription count = %d, want 1", count)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/discord/channels", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d", rec.Code)
	}
	var rows []Subscription
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(rows) != 1 || rows[0].ChannelID != 123 || rows[0].ChannelName != "general" {
		t.Fatalf("unexpected list: %+v", rows)
	}
	// The connection id is deliberately hidden from API responses.
	if strings.Contains(rec.Body.String(), "service_connection_id") {
		t.Fatalf("response exposes the connection id: %s", rec.Body.String())
	}
	var stored Subscription
	if err := db.First(&stored).Error; err != nil || stored.ServiceConnectionID != connection.ID {
		t.Fatalf("stored subscription = %+v, %v", stored, err)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/services/discord/channels/123", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE status = %d, body = %s", rec.Code, rec.Body.String())
	}
	count = 0
	db.Model(&Subscription{}).Count(&count)
	if count != 0 {
		t.Fatalf("subscription count after delete = %d, want 0", count)
	}
}

func TestChannelHandlerValidation(t *testing.T) {
	tests := map[string]struct {
		userID string
		body   string
		status int
	}{
		"invalid channel": {userID: "7", body: `{"channel_id":"../evil"}`, status: http.StatusBadRequest},
		"missing channel": {userID: "7", body: `{}`, status: http.StatusBadRequest},
		"no connection":   {userID: "8", body: `{"channel_id":"123"}`, status: http.StatusNotFound},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			db := channelsDB(t)
			if tt.userID == "7" {
				channelConnection(t, db, 7, nil)
			}
			router := channelsRouter(db, tt.userID, fakeResolver{guildID: 555, id: 123, name: "general"})
			req := httptest.NewRequest(http.MethodPost, "/services/discord/channels", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tt.status, rec.Body.String())
			}
		})
	}
}

func TestChannelHandlerRequiresReauthorization(t *testing.T) {
	db := channelsDB(t)
	expired := time.Now().Add(-time.Hour)
	channelConnection(t, db, 7, &expired)
	router := channelsRouter(db, "7", fakeResolver{guildID: 555, id: 123, name: "general"})

	req := httptest.NewRequest(http.MethodPost, "/services/discord/channels", strings.NewReader(`{"channel_id":"123"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "reauthorize") {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestChannelHandlerReportsResolverFailure(t *testing.T) {
	db := channelsDB(t)
	channelConnection(t, db, 7, nil)
	router := channelsRouter(db, "7", fakeResolver{err: context.DeadlineExceeded})

	req := httptest.NewRequest(http.MethodPost, "/services/discord/channels", strings.NewReader(`{"channel_id":"123"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502; body = %s", rec.Code, rec.Body.String())
	}
}
