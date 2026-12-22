package webhooks

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"main.go/contracts"
)

// CreateGithubWebhook godoc
//
//	@Summary		Create a GitHub repository webhook
//	@Description	Create an AREA-managed webhook using the authenticated user's stored GitHub OAuth connection. The URL and secret come from server configuration and are never accepted from the client.
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		createWebhookRequest	true	"Repository owner, name and requested events (push, pull_request)"
//	@Success		201		{object}	createWebhookResponse
//	@Failure		400		{object}	map[string]string	"Invalid request"
//	@Failure		401		{object}	map[string]string	"Expired or missing token"
//	@Failure		403		{object}	map[string]string	"Insufficient permissions"
//	@Failure		404		{object}	map[string]string	"Connection or repository not found"
//	@Failure		409		{object}	map[string]string	"Webhook already exists"
//	@Failure		502		{object}	map[string]string	"Service API failure"
//	@Failure		500		{object}	map[string]string	"Server error"
//	@Router			/services/github/webhooks [post]
func CreateGithubWebhook(service *Service) gin.HandlerFunc {
	return CreateWebhookFor(service, "github")
}

// CreateWebhookFor binds a fixed service name to the generic create handler.
// It lets each provider keep a dedicated route without duplicating logic.
func CreateWebhookFor(service *Service, serviceName string) gin.HandlerFunc {
	return createWebhookHandler(service, serviceName)
}

// CreateDiscordWebhook godoc
//
//	@Summary		Create a Discord channel webhook
//	@Description	Install an AREA incoming webhook in a Discord channel using the authenticated user's Discord connection and the server-side bot token.
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		createWebhookRequest	true	"Channel id in target and events [\"message\"]"
//	@Success		201		{object}	createWebhookResponse
//	@Failure		400		{object}	map[string]string	"Invalid request"
//	@Failure		403		{object}	map[string]string	"Bot lacks MANAGE_WEBHOOKS"
//	@Failure		404		{object}	map[string]string	"Connection or channel not found"
//	@Failure		409		{object}	map[string]string	"Webhook already exists"
//	@Router			/services/discord/webhooks [post]
func CreateDiscordWebhook(service *Service) gin.HandlerFunc {
	return CreateWebhookFor(service, "discord")
}

// CreateWebhook godoc
//
//	@Summary		Create a service webhook
//	@Description	Create a webhook for any registered service using the authenticated user's stored connection.
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			service	path		string					true	"Service name (for example GitHub)"
//	@Param			request	body		createWebhookRequest	true	"Target and requested events"
//	@Success		201		{object}	createWebhookResponse
//	@Failure		400		{object}	map[string]string	"Invalid request"
//	@Failure		401		{object}	map[string]string	"Expired or missing token"
//	@Failure		403		{object}	map[string]string	"Insufficient permissions"
//	@Failure		404		{object}	map[string]string	"Unknown service, connection or resource"
//	@Failure		409		{object}	map[string]string	"Webhook already exists"
//	@Failure		502		{object}	map[string]string	"Service API failure"
//	@Router			/services/{service}/webhooks [post]
func CreateWebhook(service *Service) gin.HandlerFunc {
	return createWebhookHandler(service, "")
}

func createWebhookHandler(service *Service, defaultService string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := parseUserID(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}

		serviceName := c.Param("service")
		if serviceName == "" {
			serviceName = defaultService
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBodyBytes)
		var input createWebhookRequest
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		target := input.Target
		if target == "" && input.Owner != "" && input.Repo != "" {
			target = input.Owner + "/" + input.Repo
		}
		result, err := service.Create(c.Request.Context(), serviceName, userID, contracts.CreateInput{
			Target: target,
			Events: input.Events,
			Attributes: map[string]any{
				"owner": input.Owner,
				"repo":  input.Repo,
			},
		})
		if err != nil {
			writeServiceError(c, err)
			return
		}
		c.JSON(http.StatusCreated, result)
	}
}

func writeServiceError(c *gin.Context, err error) {
	var serviceErr *ServiceError
	if !errors.As(err, &serviceErr) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create webhook"})
		return
	}

	body := gin.H{"error": serviceErr.Message}
	if serviceErr.Reauthorize {
		body["reauthorize"] = true
	}
	for key, value := range serviceErr.Extras {
		body[key] = value
	}
	c.JSON(serviceErr.Status, body)
}

func parseUserID(c *gin.Context) (uint, error) {
	raw, ok := c.Get("user_id")
	if !ok {
		return 0, errors.New("no user id in context")
	}
	rawID, ok := raw.(string)
	if !ok {
		return 0, errors.New("invalid user id in context")
	}
	userID, err := strconv.ParseUint(strings.TrimSpace(rawID), 10, 64)
	if err != nil || userID == 0 {
		return 0, errors.New("invalid user id in context")
	}
	return uint(userID), nil
}

// isDuplicateError covers both GORM's translated error and a database-level
// unique violation when translation is not enabled.
func isDuplicateError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate key") || strings.Contains(message, "unique constraint")
}
