package discordchannels

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"main.go/contracts"
	"main.go/services/providers"
)

const serviceName = "Discord"

type createChannelRequest struct {
	ChannelID string `json:"channel_id" binding:"required"`
}

// List godoc
//
//	@Summary		List Discord message channels
//	@Description	Return the Discord channels whose messages may trigger this user's workflows.
//	@Tags			discord
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		Subscription
//	@Failure		401	{object}	map[string]string
//	@Failure		404	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/services/discord/channels [get]
func List(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		connection, err := connectionFor(c, db)
		if err != nil {
			writeError(c, err)
			return
		}
		rows, err := ListForUser(c.Request.Context(), db, connection.UserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list Discord channels"})
			return
		}
		c.JSON(http.StatusOK, rows)
	}
}

// Add godoc
//
//	@Summary		Allow a Discord channel to trigger workflows
//	@Description	Verify the channel with Discord's API and add it to the current user's allowlist.
//	@Tags			discord
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		createChannelRequest	true	"Discord channel id"
//	@Success		201		{object}	Subscription
//	@Failure		400	{object}	map[string]string
//	@Failure		401	{object}	map[string]string
//	@Failure		404	{object}	map[string]string
//	@Failure		502	{object}	map[string]string
//	@Router			/services/discord/channels [post]
func CreateChannel(db *gorm.DB, resolver ChannelResolver) gin.HandlerFunc {
	return func(c *gin.Context) {
		connection, err := connectionFor(c, db)
		if err != nil {
			writeError(c, err)
			return
		}

		var input createChannelRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		id, err := parseSnowflake(input.ChannelID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "channel_id must be a Discord snowflake"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 6*time.Second)
		defer cancel()
		guildID, channelID, name, err := resolver.Channel(ctx, input.ChannelID)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "could not verify channel with Discord"})
			return
		}
		if channelID != id {
			c.JSON(http.StatusBadGateway, gin.H{"error": "Discord returned a different channel id"})
			return
		}

		if err := Add(ctx, db, connection.ID, guildID, channelID, name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save Discord channel"})
			return
		}
		row := Subscription{
			ServiceConnectionID: connection.ID,
			GuildID:             guildID,
			ChannelID:           channelID,
			ChannelName:         name,
		}
		c.JSON(http.StatusCreated, row)
	}
}

// Remove godoc
//
//	@Summary		Stop a Discord channel from triggering workflows
//	@Tags			discord
//	@Produce		json
//	@Security		BearerAuth
//	@Param			channel_id	path	string	true	"Discord channel id"
//	@Success		204
//	@Failure		400	{object}	map[string]string
//	@Failure		401	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/services/discord/channels/{channel_id} [delete]
func DeleteChannel(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		connection, err := connectionFor(c, db)
		if err != nil {
			writeError(c, err)
			return
		}
		id, err := parseSnowflake(c.Param("channel_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "channel_id must be a Discord snowflake"})
			return
		}
		if err := Remove(c.Request.Context(), db, connection.ID, id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not remove Discord channel"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

type handlerError struct {
	status      int
	message     string
	reauthorize bool
}

func (e *handlerError) Error() string { return e.message }

func connectionFor(c *gin.Context, db *gorm.DB) (*contracts.Connection, error) {
	raw, ok := c.Get("user_id")
	if !ok {
		return nil, &handlerError{status: http.StatusUnauthorized, message: "authentication required"}
	}
	rawID, ok := raw.(string)
	if !ok {
		return nil, &handlerError{status: http.StatusUnauthorized, message: "authentication required"}
	}
	userID, err := strconv.ParseUint(strings.TrimSpace(rawID), 10, 64)
	if err != nil || userID == 0 {
		return nil, &handlerError{status: http.StatusUnauthorized, message: "authentication required"}
	}

	provider := providers.ServiceConnections{}
	connection, err := provider.Get(c.Request.Context(), db, uint(userID), serviceName)
	if err != nil {
		if errors.Is(err, contracts.ErrConnectionNotFound) {
			return nil, &handlerError{status: http.StatusNotFound, message: "no Discord connection found for this user"}
		}
		return nil, &handlerError{status: http.StatusInternalServerError, message: "could not load service connection"}
	}
	if _, err := provider.ValidToken(connection); err != nil {
		return nil, &handlerError{
			status:      http.StatusUnauthorized,
			message:     "Discord connection is no longer valid",
			reauthorize: true,
		}
	}
	return connection, nil
}

func writeError(c *gin.Context, err error) {
	var he *handlerError
	if !errors.As(err, &he) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load service connection"})
		return
	}
	body := gin.H{"error": he.message}
	if he.reauthorize {
		body["reauthorize"] = true
	}
	c.JSON(he.status, body)
}

func parseSnowflake(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 20 {
		return 0, ErrInvalidChannel
	}
	for _, r := range raw {
		if r < '0' || r > '9' {
			return 0, ErrInvalidChannel
		}
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, ErrInvalidChannel
	}
	return id, nil
}
