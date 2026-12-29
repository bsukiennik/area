// Package discord is the Discord adapter for the service-agnostic webhooks
// core. Discord-specific configuration, validation and REST calls live here;
// the core never learns about Discord's API or credentials.
//
// Discord's "incoming webhooks" are outbound: AREA posts messages to a channel
// through them. Discord does not deliver guild channel messages to an HTTP
// endpoint, so this adapter intentionally implements contracts.Creator only
// and registers no contracts.Receiver. See docs/discord-webhooks.md.
package discord

import (
	"errors"
	"net/url"
	"os"
	"strings"

	"main.go/services/discordapi"
)

const (
	serviceName  = "Discord"
	webhookName  = "AREA"
	messageEvent = "message"
)

// Config holds the server-side credentials used to install channel webhooks.
// A bot token with MANAGE_WEBHOOKS is required; user OAuth tokens cannot be
// used for this Discord API endpoint.
type Config struct {
	APIURL   string
	BotToken string
}

// LoadConfig reads Discord configuration. APIURL is always populated so the
// client can be built even when the bot token is missing; in that case the
// returned error explains why webhook creation is unavailable.
func LoadConfig() (Config, error) {
	cfg := Config{
		APIURL:   strings.TrimSpace(os.Getenv("DISCORD_API_URL")),
		BotToken: os.Getenv("DISCORD_BOT_TOKEN"),
	}
	if cfg.APIURL == "" {
		cfg.APIURL = discordapi.DefaultBaseURL
	}
	if cfg.BotToken == "" {
		return cfg, errors.New("DISCORD_BOT_TOKEN must be configured")
	}
	parsed, err := url.ParseRequestURI(cfg.APIURL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return cfg, errors.New("DISCORD_API_URL must be an absolute http(s) URL")
	}
	return cfg, nil
}
