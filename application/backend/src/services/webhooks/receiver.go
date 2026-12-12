package webhooks

import (
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"main.go/contracts"
)

// maxWebhookBodyBytes bounds every incoming delivery body (5 MiB).
const maxWebhookBodyBytes = 5 << 20

// WebhookReceiver godoc
//
//	@Summary		Receive a service webhook delivery
//	@Description	Verify a service-specific signature, normalize the delivery and queue it for asynchronous workflow processing. No AREA JWT is used.
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Param			service				path		string	true	"Service name (for example GitHub)"
//	@Param			X-Hub-Signature-256	header		string	false	"GitHub HMAC-SHA256 signature (sha256=...)"
//	@Success		202	{object}	map[string]interface{}	"Delivery accepted or ignored"
//	@Failure		400	{object}	map[string]string		"Invalid payload"
//	@Failure		401	{object}	map[string]string		"Invalid signature"
//	@Failure		404	{object}	map[string]string		"Unknown service"
//	@Router			/webhooks/{service} [post]
func WebhookReceiver(registry *Registry, dispatcher Dispatcher, defaultService string) gin.HandlerFunc {
	return func(c *gin.Context) {
		service := c.Param("service")
		if service == "" {
			service = defaultService
		}
		adapter := registry.Receiver(service)
		if adapter == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "unknown webhook service"})
			return
		}

		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBodyBytes)
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "could not read payload"})
			return
		}

		// Verification and parsing are the adapter's responsibility and always
		// happen before the delivery is queued.
		event, err := adapter.Verify(body, c.Request.Header)
		if err != nil {
			if errors.Is(err, contracts.ErrInvalidSignature) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid signature"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
			return
		}

		if !adapter.Supports(event) {
			c.JSON(http.StatusAccepted, gin.H{
				"status":      "ignored",
				"service":     service,
				"event":       event.Type,
				"delivery_id": event.DeliveryID,
			})
			return
		}

		if dispatcher != nil {
			dispatcher.Dispatch(event)
		}
		c.JSON(http.StatusAccepted, gin.H{
			"status":          "accepted",
			"service":         service,
			"event":           event.Type,
			"delivery_id":     event.DeliveryID,
			"resource_id":     event.ResourceID,
			"resource_name":   event.ResourceName,
			"repository_id":   event.ResourceID,
			"repository_name": event.ResourceName,
		})
	}
}

// CreateGithubWebhook keeps the original GitHub receiver route working while
// delegating to the generic handler above.
//
//	@Summary		Receive a GitHub webhook delivery
//	@Description	Verify the GitHub HMAC-SHA256 signature and queue the delivery for asynchronous workflow processing. Authenticated with X-Hub-Signature-256, no AREA JWT.
//	@Tags			webhooks
//	@Accept			json
//	@Produce		json
//	@Param			X-Hub-Signature-256	header		string	true	"GitHub HMAC-SHA256 signature (sha256=...)"
//	@Param			X-GitHub-Event		header		string	true	"GitHub event name"
//	@Param			X-GitHub-Delivery	header		string	true	"Unique delivery id"
//	@Success		202	{object}	map[string]interface{}	"Delivery accepted or ignored"
//	@Failure		400	{object}	map[string]string		"Invalid JSON payload"
//	@Failure		401	{object}	map[string]string		"Invalid or missing signature"
//	@Router			/webhooks/github [post]
func GithubWebhookReceiver(registry *Registry, dispatcher Dispatcher, defaultService string) gin.HandlerFunc {
	return WebhookReceiver(registry, dispatcher, defaultService)
}
