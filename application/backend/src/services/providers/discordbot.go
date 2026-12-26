package providers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
	"gorm.io/gorm"
	"main.go/contracts"
	"main.go/services/discordapi"
)

// Bot permissions requested by the invite link: view channels, send messages,
// read message history (needed by the Gateway trigger) and manage webhooks
// (needed by the Send Discord message reaction).
const (
	permissionAdministrator  int64 = 1 << 3
	permissionManageGuild    int64 = 1 << 5
	permissionViewChannel    int64 = 1 << 10
	permissionSendMessages   int64 = 1 << 11
	permissionReadHistory    int64 = 1 << 12
	permissionManageWebhooks int64 = 1 << 13
)

const botPermissions = permissionViewChannel | permissionSendMessages |
	permissionReadHistory | permissionManageWebhooks

// InviteGuild is a server the user can invite the bot to.
type InviteGuild struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type inviteResponse struct {
	URL    string        `json:"url"`
	Guilds []InviteGuild `json:"guilds"`
}

// DiscordBotInvite godoc
//
//	@Summary		Build a Discord bot invite link
//	@Description	Use the saved Discord connection to list the user's servers and build an OAuth2 invite URL from server-side configuration. No bot token is exposed.
//	@Tags			providers
//	@Produce		json
//	@Security		BearerAuth
//	@Param			guild_id	query		string	false	"Preselect a server and lock the picker"
//	@Success		200		{object}	inviteResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		404		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/providers/discord/bot-invite [get]
func DiscordBotInvite(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := inviteUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}

		provider := ServiceConnections{}
		connection, err := provider.Get(c.Request.Context(), db, userID, "Discord")
		if err != nil {
			if errors.Is(err, contracts.ErrConnectionNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "no Discord connection found for this user"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load service connection"})
			return
		}
		token, err := provider.ValidToken(connection)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":       "Discord connection is no longer valid",
				"reauthorize": true,
			})
			return
		}

		clientID := strings.TrimSpace(os.Getenv("DISCORD_ID"))
		if clientID == "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Discord application is not configured"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
		defer cancel()
		client := discordapi.New(0, os.Getenv("DISCORD_API_URL"))

		// An app with Authorization Code Grant enabled rejects the simple
		// bot invite ("integration requires code grant"). Detect it and build
		// the full flow instead; both are supported without portal changes.
		codeGrant := false
		if botToken := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN")); botToken != "" {
			if app, appErr := client.GetApplication(ctx, botToken); appErr == nil && app != nil {
				codeGrant = app.BotRequireCodeGrant
			}
		}

		guilds, err := client.ListUserGuilds(ctx, token)
		if err != nil {
			// The guild picker is a convenience: the generic invite URL only
			// needs server configuration, so keep it usable when Discord is
			// temporarily unreachable.
			guilds = nil
		}

		inviteGuilds := make([]InviteGuild, 0, len(guilds))
		for _, guild := range guilds {
			if guild.Permissions&permissionAdministrator == 0 && guild.Permissions&permissionManageGuild == 0 {
				continue
			}
			inviteGuilds = append(inviteGuilds, InviteGuild{ID: guild.ID, Name: guild.Name})
		}

		values := url.Values{}
		values.Set("client_id", clientID)
		values.Set("scope", "bot")
		values.Set("permissions", strconv.FormatInt(botPermissions, 10))
		if codeGrant {
			callback := strings.TrimSpace(os.Getenv("DISCORD_REDIRECT_URL"))
			if callback == "" {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Discord OAuth callback is not configured"})
				return
			}
			state := xid.New().String()
			session := sessions.Default(c)
			session.Set("state", state)
			session.Set("user_id", strconv.FormatUint(uint64(userID), 10))
			session.Set("bot_invite", true)
			if err := session.Save(); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save invite session"})
				return
			}
			values.Set("response_type", "code")
			values.Set("redirect_uri", callback)
			values.Set("state", state)
		}
		// Without code grant there is no redirect_uri: Discord redirects to
		// the first registered URI (the AREA callback), which recognizes the
		// bot-invite return and sends the user back to the frontend.
		if rawID := strings.TrimSpace(c.Query("guild_id")); rawID != "" {
			if !validSnowflake(rawID) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "guild_id must be a Discord snowflake"})
				return
			}
			values.Set("guild_id", rawID)
			values.Set("disable_guild_select", "true")
		}

		c.JSON(http.StatusOK, inviteResponse{
			URL:    "https://discord.com/oauth2/authorize?" + values.Encode(),
			Guilds: inviteGuilds,
		})
	}
}

func inviteUserID(c *gin.Context) (uint, error) {
	raw, ok := c.Get("user_id")
	if !ok {
		return 0, errors.New("no user id in context")
	}
	rawID, ok := raw.(string)
	if !ok {
		return 0, errors.New("invalid user id in context")
	}
	id, err := strconv.ParseUint(strings.TrimSpace(rawID), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid user id in context")
	}
	return uint(id), nil
}

func validSnowflake(id string) bool {
	if len(id) == 0 || len(id) > 20 {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
