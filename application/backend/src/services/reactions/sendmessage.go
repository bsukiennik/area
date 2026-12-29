package reactions

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"main.go/contracts"
	"main.go/services/discordapi"
	"main.go/services/discordwebhooks"
)

// SendMessageName matches the catalog reaction name seeded in the database.
const SendMessageName = "Send Discord message"

const (
	discordServiceName  = "Discord"
	discordMessageEvent = "message_create"
)

// SendMessage is the Discord REAction of the webhook system. It posts a short
// message to the Discord channel webhook installed by the workflow owner when
// a workflow fires, whether its Action came from GitHub's webhooks or from a
// Discord Gateway message. Discord incoming webhooks are outbound only, so
// Discord has no HTTP Receiver in the webhooks registry.
//
// The webhook credential is read from discord_webhooks, never from the request
// or from the event. allowed_mentions is empty so a repository or user name
// coming from a third-party payload cannot mention everyone in the channel.
// The message is bounded to Discord's 2000-character limit by the API client.
type SendMessage struct {
	DB      *gorm.DB
	Discord *discordapi.Client
}

func NewSendMessage(db *gorm.DB, client *discordapi.Client) *SendMessage {
	return &SendMessage{DB: db, Discord: client}
}

func (h *SendMessage) Name() string { return SendMessageName }

func (h *SendMessage) Execute(ctx context.Context, rc contracts.ReactionContext) error {
	if h == nil || h.DB == nil || h.Discord == nil {
		return errors.New("discord reaction is not configured")
	}

	ownerID, err := workflowOwner(ctx, h.DB, rc.WorkflowID)
	if err != nil {
		return err
	}
	webhook, err := discordwebhooks.LatestForUser(ctx, h.DB, ownerID)
	if err != nil {
		return errors.New("could not load the Discord webhook")
	}
	if webhook == nil {
		return errors.New("no Discord webhook configured for this user")
	}

	actionName, serviceName := workflowAction(ctx, h.DB, rc.WorkflowID)
	return h.Discord.ExecuteWebhook(ctx,
		strconv.FormatInt(webhook.DiscordWebhookID, 10), webhook.Token,
		messageFor(rc.Event, actionName, serviceName))
}

// workflowOwner avoids trusting a user id from the webhook payload: the owner
// is the one stored with the workflow that selected this reaction.
func workflowOwner(ctx context.Context, db *gorm.DB, workflowID int64) (uint, error) {
	var ownerID uint
	err := db.WithContext(ctx).
		Table("workflows").
		Select("owner_id").
		Where("id = ?", workflowID).
		Scan(&ownerID).Error
	if err != nil {
		return 0, errors.New("could not load the workflow owner")
	}
	if ownerID == 0 {
		return 0, errors.New("workflow not found")
	}
	return ownerID, nil
}

// workflowAction resolves the catalog Action selected by the workflow. Its
// name is the human-readable one shown in the editor (for example "On pull
// request"), not the raw webhook event type. A failed lookup falls back to the
// event's own service and type.
func workflowAction(ctx context.Context, db *gorm.DB, workflowID int64) (actionName, serviceName string) {
	var row struct {
		ActionName  string `gorm:"column:action_name"`
		ServiceName string `gorm:"column:service_name"`
	}
	err := db.WithContext(ctx).
		Table("workflows AS w").
		Select("a.name AS action_name, s.name AS service_name").
		Joins("JOIN actions AS a ON a.id = w.action_id").
		Joins("JOIN services AS s ON s.id = a.service_id").
		Where("w.id = ?", workflowID).
		Scan(&row).Error
	if err != nil {
		return "", ""
	}
	return row.ActionName, row.ServiceName
}

// messageFor builds a deterministic, single-line message. Values come from
// third-party payloads, so newlines are collapsed before sending. Discord
// message triggers get the richer "new message from <user> in <server>,
// #<channel>" wording; every other trigger reports the catalog action name
// and its service.
func messageFor(event contracts.Event, actionName, serviceName string) string {
	if event.Service == discordServiceName && event.Type == discordMessageEvent {
		author := stringAttr(event, contracts.AttrAuthorName)
		if author == "" {
			author = stringAttr(event, contracts.AttrAuthorID)
		}
		if author == "" {
			author = "someone"
		}
		server := stringAttr(event, contracts.AttrGuildName)
		if server == "" {
			server = stringAttr(event, contracts.AttrGuildID)
		}
		if server == "" {
			server = "your server"
		}
		channel := strings.TrimLeft(strings.TrimSpace(event.ResourceName), "#")
		if channel == "" {
			channel = "unknown-channel"
		}
		return fmt.Sprintf("AREA - new message from %s in %s, #%s",
			sanitizeLine(author), sanitizeLine(server), sanitizeLine(channel))
	}

	action := strings.TrimSpace(actionName)
	if action == "" {
		action = strings.TrimSpace(event.Type)
	}
	if action == "" {
		action = "unknown action"
	}
	service := strings.TrimSpace(serviceName)
	if service == "" {
		service = strings.TrimSpace(event.Service)
	}
	if service == "" {
		service = "unknown service"
	}
	return fmt.Sprintf("AREA - New action : %s triggered by service %s",
		sanitizeLine(action), sanitizeLine(service))
}

func stringAttr(event contracts.Event, key string) string {
	value, _ := event.Attributes[key].(string)
	return strings.TrimSpace(value)
}

func sanitizeLine(value string) string {
	value = strings.ReplaceAll(value, "\r", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	return strings.Join(strings.Fields(value), " ")
}
