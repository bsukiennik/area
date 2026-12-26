// Package discordapi contains the small subset of the Discord REST API needed
// by the webhook integration. Keeping HTTP calls here makes them easy to mock
// in tests and keeps bot tokens and webhook tokens out of HTTP handlers.
package discordapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is Discord's versioned REST API root.
const DefaultBaseURL = "https://discord.com/api/v10"

// APIError describes a non-2xx reply from Discord. Message is sanitized before
// it is stored here so a bot token or webhook token can never leak.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("discord api returned status %d: %s", e.StatusCode, e.Message)
}

// Channel is the authoritative identity of a Discord channel. IDs are parsed
// from Discord's string-encoded snowflakes into int64 for storage.
type Channel struct {
	ID      int64
	Name    string
	GuildID int64
}

// Guild is a server the connected Discord user belongs to. Permissions is
// Discord's string-encoded permission bitfield for that user in the guild.
type Guild struct {
	ID          string
	Name        string
	Permissions int64
}

// Webhook is the non-sensitive subset of a created incoming webhook. Token is
// only kept in memory long enough to be stored in discord_webhooks; it is
// never returned by an API handler or written to a log.
type Webhook struct {
	ID        int64
	Token     string
	ChannelID int64
	GuildID   int64
}

// Client talks to the Discord REST API.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// New builds a Client. baseURL may be overridden in tests to point at a mock
// server; an empty value uses Discord's public API.
func New(timeout time.Duration, baseURL string) *Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    strings.TrimRight(baseURL, "/"),
	}
}

type discordError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type createWebhookRequest struct {
	Name string `json:"name"`
}

type executeWebhookRequest struct {
	Content         string `json:"content"`
	AllowedMentions struct {
		Parse []string `json:"parse"`
	} `json:"allowed_mentions"`
}

// GetChannel resolves a channel id to its stable identity. The call is made
// with the server-side bot token, not with a user's OAuth token.
func (c *Client) GetChannel(ctx context.Context, botToken, channelID string) (*Channel, error) {
	if !validSnowflake(channelID) {
		return nil, errors.New("invalid discord channel id")
	}
	req, err := c.newRequest(ctx, http.MethodGet, "/channels/"+channelID, botToken, nil)
	if err != nil {
		return nil, err
	}

	var raw struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		GuildID string `json:"guild_id"`
	}
	if err := c.do(req, botToken, &raw); err != nil {
		return nil, err
	}
	id, err := parseSnowflake(raw.ID)
	if err != nil || id == 0 {
		return nil, errors.New("discord channel response is missing an id")
	}
	guildID, _ := parseSnowflake(raw.GuildID)
	return &Channel{ID: id, Name: raw.Name, GuildID: guildID}, nil
}

// Application describes the settings that affect bot installation.
type Application struct {
	BotRequireCodeGrant bool
	BotPublic           bool
}

// GetApplication reads the application's bot settings with the bot token. A
// failing call is not fatal: the invite handler falls back to the simple
// (callback-less) bot flow.
func (c *Client) GetApplication(ctx context.Context, botToken string) (*Application, error) {
	if strings.TrimSpace(botToken) == "" {
		return nil, errors.New("discord bot token is missing")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/oauth2/applications/@me", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bot "+botToken)

	var raw struct {
		BotRequireCodeGrant bool `json:"bot_require_code_grant"`
		BotPublic           bool `json:"bot_public"`
	}
	if err := c.do(req, botToken, &raw); err != nil {
		return nil, err
	}
	return &Application{BotRequireCodeGrant: raw.BotRequireCodeGrant, BotPublic: raw.BotPublic}, nil
}

// ListUserGuilds returns the guilds of the user whose OAuth token is supplied.
// Unlike the bot-token calls above, this endpoint must use the user's token:
// it is what proves which servers the user can invite the bot to.
func (c *Client) ListUserGuilds(ctx context.Context, userToken string) ([]Guild, error) {
	if strings.TrimSpace(userToken) == "" {
		return nil, errors.New("discord user token is missing")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/users/@me/guilds", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+userToken)

	var raw []struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Permissions string `json:"permissions"`
	}
	if err := c.do(req, userToken, &raw); err != nil {
		return nil, err
	}
	guilds := make([]Guild, 0, len(raw))
	for _, item := range raw {
		permissions, _ := strconv.ParseInt(item.Permissions, 10, 64)
		guilds = append(guilds, Guild{ID: item.ID, Name: item.Name, Permissions: permissions})
	}
	return guilds, nil
}

// CreateWebhook creates an incoming channel webhook. This requires a bot token
// with the MANAGE_WEBHOOKS permission in the target channel. Discord returns
// the webhook token only for incoming webhooks.
func (c *Client) CreateWebhook(ctx context.Context, botToken, channelID, name string) (*Webhook, error) {
	if !validSnowflake(channelID) {
		return nil, errors.New("invalid discord channel id")
	}
	req, err := c.newRequest(ctx, http.MethodPost, "/channels/"+channelID+"/webhooks", botToken, createWebhookRequest{Name: name})
	if err != nil {
		return nil, err
	}

	var raw struct {
		ID        string `json:"id"`
		Token     string `json:"token"`
		ChannelID string `json:"channel_id"`
		GuildID   string `json:"guild_id"`
	}
	if err := c.do(req, botToken, &raw); err != nil {
		return nil, err
	}
	id, err := parseSnowflake(raw.ID)
	if err != nil || id == 0 || raw.Token == "" {
		return nil, errors.New("discord webhook response is missing identity fields")
	}
	webhook := &Webhook{ID: id, Token: raw.Token}
	webhook.ChannelID, _ = parseSnowflake(raw.ChannelID)
	webhook.GuildID, _ = parseSnowflake(raw.GuildID)
	return webhook, nil
}

// ExecuteWebhook posts a message through a channel webhook. No bot token is
// used here: the webhook token in the URL is the credential. wait=true makes
// Discord return errors for messages it did not actually save.
func (c *Client) ExecuteWebhook(ctx context.Context, webhookID, webhookToken, content string) error {
	if !validSnowflake(webhookID) || webhookToken == "" {
		return errors.New("invalid discord webhook credentials")
	}
	if strings.TrimSpace(content) == "" {
		return errors.New("message content is empty")
	}

	body := executeWebhookRequest{Content: truncate(content, 2000)}
	body.AllowedMentions.Parse = []string{}
	path := fmt.Sprintf("/webhooks/%s/%s?wait=true", url.PathEscape(webhookID), url.PathEscape(webhookToken))
	req, err := c.newRequest(ctx, http.MethodPost, path, "", body)
	if err != nil {
		return err
	}
	return c.do(req, webhookToken, nil)
}

func (c *Client) newRequest(ctx context.Context, method, path, token string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bot "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// do performs the request and decodes a successful JSON response. Response
// bodies are bounded and error messages are sanitized with the credentials
// used for the call before they are returned to callers.
func (c *Client) do(req *http.Request, sensitive string, out any) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("discord request failed: %s", sanitize(err.Error(), sensitive))
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("could not read discord response: %s", sanitize(err.Error(), sensitive))
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Message: discordMessage(raw, sensitive)}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return errors.New("could not decode discord response")
	}
	return nil
}

// discordMessage returns only the safe part of a Discord error body. The raw
// body is never returned and any credential that appears in it is redacted.
func discordMessage(body []byte, sensitive string) string {
	var detail discordError
	if err := json.Unmarshal(body, &detail); err != nil {
		return "request rejected by discord"
	}
	message := detail.Message
	if message == "" {
		message = "request rejected by discord"
	}
	if len(message) > 200 {
		message = message[:200] + "…"
	}
	return sanitize(message, sensitive)
}

// sanitize removes a credential from text that may surface in an error. Empty
// values are ignored so an unset token cannot redact every character.
func sanitize(text, sensitive string) string {
	if sensitive == "" {
		return text
	}
	return strings.ReplaceAll(text, sensitive, "[redacted]")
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

func parseSnowflake(id string) (int64, error) {
	if id == "" {
		return 0, nil
	}
	var value int64
	_, err := fmt.Sscan(id, &value)
	return value, err
}

func truncate(text string, max int) string {
	if len(text) <= max {
		return text
	}
	return text[:max]
}
