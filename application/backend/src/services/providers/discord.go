package providers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"main.go/services"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

// discordEndpoint is Discord's OAuth2 authorization and token exchange URLs.
// golang.org/x/oauth2 does not ship a Discord provider, so it is declared here.
var discordEndpoint = oauth2.Endpoint{
	AuthURL:  "https://discord.com/oauth2/authorize",
	TokenURL: "https://discord.com/api/oauth2/token",
}

type discordUser struct {
	// Discord IDs are snowflakes (64-bit values), kept as strings to avoid
	// precision loss when they are unmarshalled or written to the database.
	ID       string `json:"id"`
	Username string `json:"username"`
}

func GetDiscordOAuthURL() (*oauth2.Config, string, error) {
	discordID := os.Getenv("DISCORD_ID")
	discordSecret := os.Getenv("DISCORD_SECRET")
	redirectURL := os.Getenv("DISCORD_REDIRECT_URL")

	if discordID == "" || discordSecret == "" || redirectURL == "" {
		return nil, "", errors.New("Error retrieving discord url infos")
	}

	discordConfig := &oauth2.Config{
		ClientID:     discordID,
		ClientSecret: discordSecret,
		RedirectURL:  redirectURL,
		// identify is enough for the callback (id/username). guilds is kept so
		// the delegated token can later read the user's servers for Discord
		// actions/reactions. Users who connected before these scopes were
		// added must reauthorize.
		Scopes: []string{
			"identify",
			"guilds",
		},
		Endpoint: discordEndpoint,
	}

	state := xid.New().String()
	return discordConfig, state, nil
}

// ConnectOAuthDiscord godoc
//
//	@Summary		Start Discord OAuth connection
//	@Description	Return the Discord authorization URL. The OAuth state and user ID are saved in the session so the frontend can navigate to it.
//	@Tags			providers
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/providers/oauth/discord [get]
func ConnectOAuthDiscord(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		active, err := services.ActiveByName(db, "Discord")
		if err != nil || !active {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Discord service is disabled"})
			return
		}
		config, state, err := GetDiscordOAuthURL()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "0" + err.Error()})
			return
		}

		redirectURL := config.AuthCodeURL(state)

		userID, _ := c.Get("user_id")
		session := sessions.Default(c)
		session.Set("state", state)
		session.Set("user_id", userID)

		serr := session.Save()
		if serr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "1" + serr.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"url": redirectURL})
	}
}

func CreateDiscordConnection(c *gin.Context, token *oauth2.Token, db *gorm.DB, user discordUser, userID any) *ServiceConnection {
	var discordService services.Service

	if err := db.Where("name = ?", "Discord").First(&discordService).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "2" + err.Error()})
		return nil
	}

	userIDUint, err := strconv.ParseUint(userID.(string), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return nil
	}

	connection := &ServiceConnection{
		UserID:            uint(userIDUint),
		ServiceID:         discordService.ID,
		ExternalAccountID: user.ID,
		AccountName:       user.Username,
		AccessToken:       token.AccessToken,
		TokenExpiresAt:    &token.Expiry,
	}
	return connection
}

// DiscordOAuthCallback godoc
//
//	@Summary		Complete Discord OAuth connection
//	@Description	Validate the session state, exchange the authorization code for an access token, save the service connection and redirect to the frontend /services page with the Discord account details.
//	@Tags			providers
//	@Produce		json
//	@Param			code	query		string	true	"OAuth authorization code"
//	@Param			state	query		string	true	"OAuth state saved in the session"
//	@Success		303		"See Other"
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Failure		502		{object}	map[string]string
//	@Router			/providers/oauth/discord/callback [get]
func DiscordOAuthCallback(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// The bot-invite flow has no OAuth code and no AREA state: Discord
		// simply redirects to this callback after adding the bot. Handle that
		// return instead of reporting an invalid state.
		if c.Query("code") == "" && c.Query("state") == "" {
			frontendOrigin := os.Getenv("FRONTEND_ORIGIN")
			if frontendOrigin == "" {
				frontendOrigin = "http://localhost:5173"
			}
			target := strings.TrimRight(frontendOrigin, "/") + "/services?source=discord-bot"
			if guildID := strings.TrimSpace(c.Query("guild_id")); guildID != "" {
				target += "&guild_id=" + url.QueryEscape(guildID)
			}
			c.Redirect(http.StatusSeeOther, target)
			return
		}

		session := sessions.Default(c)
		state := session.Get("state")
		userID := session.Get("user_id")
		botInvite, _ := session.Get("bot_invite").(bool)

		if state == nil || state != c.Query("state") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Session state is not set properly"})
			return
		}
		session.Delete("state")
		session.Delete("user_id")
		session.Delete("bot_invite")
		if err := session.Save(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "3" + err.Error()})
			return
		}

		config, _, err := GetDiscordOAuthURL()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "4" + err.Error()})
			return
		}

		code := c.Query("code")
		token, err := config.Exchange(c, code)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "5" + err.Error()})
			return
		}

		if botInvite {
			// Code-grant bot invite: the code was only needed to install the
			// bot in a guild, not to create an AREA connection.
			frontendOrigin := os.Getenv("FRONTEND_ORIGIN")
			if frontendOrigin == "" {
				frontendOrigin = "http://localhost:5173"
			}
			target := strings.TrimRight(frontendOrigin, "/") + "/services?source=discord-bot"
			if guildID := strings.TrimSpace(c.Query("guild_id")); guildID != "" {
				target += "&guild_id=" + url.QueryEscape(guildID)
			}
			c.Redirect(http.StatusSeeOther, target)
			return
		}

		client := config.Client(c.Request.Context(), token)
		userInfos, err := client.Get("https://discord.com/api/users/@me")

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "6" + err.Error()})
			return
		}
		if userInfos.StatusCode != http.StatusOK {
			c.JSON(http.StatusBadGateway, gin.H{"error": "Discord user lookup failed"})
			return
		}
		defer userInfos.Body.Close()

		info, err := io.ReadAll(userInfos.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "7" + err.Error()})
			return
		}

		var user discordUser
		err = json.Unmarshal(info, &user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "8" + err.Error()})
			return
		}

		connection := CreateDiscordConnection(c, token, db, user, userID)
		if connection == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Discord service not found"})
			return
		}
		if err := db.Create(connection).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "9" + err.Error()})
			return
		}

		frontendOrigin := os.Getenv("FRONTEND_ORIGIN")
		if frontendOrigin == "" {
			frontendOrigin = "http://localhost:5173"
		}
		redirectURL, err := url.Parse(strings.TrimRight(frontendOrigin, "/") + "/services")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "10" + err.Error()})
			return
		}

		query, err := url.ParseQuery(redirectURL.RawQuery)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "11" + err.Error()})
			return
		}

		query.Add("id", user.ID)
		query.Add("login", user.Username)
		query.Add("source", "discord")
		redirectURL.RawQuery = query.Encode()

		c.Redirect(http.StatusSeeOther, redirectURL.String())
	}
}
