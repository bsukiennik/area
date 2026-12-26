package discord

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"main.go/contracts"
	"main.go/services/discordapi"
	"main.go/services/discordwebhooks"
)

// Creator installs an incoming webhook in a Discord channel through the REST
// API. Discord requires a bot token with MANAGE_WEBHOOKS for this call, so the
// Creator uses the server-side token rather than the user's OAuth token. The
// user's Discord connection is still required by the webhooks core.
type Creator struct {
	client   *discordapi.Client
	db       *gorm.DB
	botToken string
}

func NewCreator(client *discordapi.Client, db *gorm.DB, botToken string) *Creator {
	return &Creator{client: client, db: db, botToken: botToken}
}

func (c *Creator) Service() string { return serviceName }

// Validate accepts only a numeric channel snowflake in target and the single
// logical event "message". Discord channel webhooks do not subscribe to events;
// "message" means this webhook is a destination for the Send Discord message
// reaction. Keeping the event makes the request compatible with the generic
// POST /services/:service/webhooks contract.
func (c *Creator) Validate(input contracts.CreateInput) error {
	channel := channelID(input)
	if !validChannelID(channel) {
		return errors.New("target must be a Discord channel id (numeric snowflake)")
	}
	if len(input.Events) != 1 || input.Events[0] != messageEvent {
		return errors.New("discord webhooks support only the message event")
	}
	return nil
}

// Resolve verifies the channel with Discord and returns its stable identity.
// The channel id is never trusted from the client without this lookup.
func (c *Creator) Resolve(ctx context.Context, _ string, input contracts.CreateInput) (contracts.Resource, error) {
	channel, err := c.client.GetChannel(ctx, c.botToken, channelID(input))
	if err != nil {
		return contracts.Resource{}, creatorFailure(err)
	}
	return contracts.Resource{ID: channel.ID, Name: channel.Name}, nil
}

// Create installs the webhook and persists its token for reactions. The token
// is returned nowhere else: CreatedWebhook contains only non-sensitive data.
func (c *Creator) Create(ctx context.Context, _ string, input contracts.CreateInput, resource contracts.Resource) (contracts.CreatedWebhook, error) {
	hook, err := c.client.CreateWebhook(ctx, c.botToken, channelID(input), webhookName)
	if err != nil {
		return contracts.CreatedWebhook{}, creatorFailure(err)
	}

	connectionID, err := parseConnectionID(input)
	if err != nil {
		return contracts.CreatedWebhook{}, &contracts.CreatorError{
			Kind:    contracts.KindBadRequest,
			Message: "missing service connection for this webhook",
		}
	}
	if err := discordwebhooks.Save(ctx, c.db, connectionID, resource.ID, resource.Name, hook.ID, hook.Token); err != nil {
		if isDuplicate(err) {
			return contracts.CreatedWebhook{}, &contracts.CreatorError{
				Kind:    contracts.KindConflict,
				Message: "a webhook already exists for this Discord channel",
			}
		}
		return contracts.CreatedWebhook{}, &contracts.CreatorError{
			Kind:    contracts.KindUnavailable,
			Message: "could not save the Discord webhook",
		}
	}

	return contracts.CreatedWebhook{
		ID:           strconv.FormatInt(hook.ID, 10),
		ResourceID:   resource.ID,
		ResourceName: resource.Name,
		Events:       []string{messageEvent},
		Active:       true,
	}, nil
}

// connection_id is injected by the webhooks core from the authenticated
// connection; clients cannot set it. It associates the stored credential with
// the right user without ever exposing a token in the request body.
func parseConnectionID(input contracts.CreateInput) (uint, error) {
	raw, _ := input.Attributes["connection_id"].(string)
	id, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("missing connection id")
	}
	return uint(id), nil
}

func channelID(input contracts.CreateInput) string {
	if id, ok := input.Attributes["channel_id"].(string); ok && id != "" {
		return strings.TrimSpace(id)
	}
	return strings.TrimSpace(input.Target)
}

func validChannelID(id string) bool {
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

func creatorFailure(err error) error {
	var apiErr *discordapi.APIError
	if !errors.As(err, &apiErr) {
		return &contracts.CreatorError{Kind: contracts.KindUnavailable, Message: "could not reach Discord"}
	}
	switch apiErr.StatusCode {
	case http.StatusBadRequest:
		return &contracts.CreatorError{Kind: contracts.KindBadRequest, Message: apiErr.Message}
	case http.StatusUnauthorized:
		return &contracts.CreatorError{Kind: contracts.KindUnauthorized, Message: "Discord rejected the bot token"}
	case http.StatusForbidden:
		return &contracts.CreatorError{
			Kind:    contracts.KindForbidden,
			Message: "the Discord bot needs MANAGE_WEBHOOKS in this channel",
		}
	case http.StatusNotFound:
		return &contracts.CreatorError{Kind: contracts.KindNotFound, Message: "Discord channel not found"}
	default:
		return &contracts.CreatorError{Kind: contracts.KindUnavailable, Message: "Discord API error"}
	}
}

func isDuplicate(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "duplicate key") || strings.Contains(message, "unique constraint")
}
