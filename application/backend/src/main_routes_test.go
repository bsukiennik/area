package main

import (
	"testing"

	"github.com/gin-gonic/gin"
)

// Gin panics on conflicting route patterns; this guards the coexistence of
// the legacy GitHub routes and the generic service routes.
func TestWebhookRouteRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := func(c *gin.Context) {}

	router.POST("/services/github/webhooks", handler)
	router.POST("/services/:service/webhooks", handler)
	router.POST("/webhooks/github", handler)
	router.POST("/webhooks/:service", handler)
}
