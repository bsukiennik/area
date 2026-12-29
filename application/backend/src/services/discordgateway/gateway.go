// Package discordgateway listens to Discord's Gateway and turns verified
// MESSAGE_CREATE events into contracts.Event deliveries. It is deliberately
// not a contracts.Receiver: Discord does not POST channel messages to an HTTP
// endpoint. The events it emits go through the same bounded dispatcher and
// worker as GitHub webhooks, so workflow matching and reactions are shared.
package discordgateway

import (
	"context"
	"errors"
	"log"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bwmarrin/discordgo"
	"gorm.io/gorm"
	"main.go/contracts"
	"main.go/services/discordchannels"
)

const serviceName = "Discord"

// EventSink is satisfied by the webhook worker's dispatcher. The interface is
// local so this package does not depend on the webhooks core.
type EventSink interface {
	Dispatch(contracts.Event) bool
}

// Listener owns a single Discord Gateway session.
type Listener struct {
	db    *gorm.DB
	token string
	sink  EventSink

	mu      sync.Mutex
	session *discordgo.Session
	once    sync.Once
	running atomic.Bool
}

func New(db *gorm.DB, token string, sink EventSink) *Listener {
	return &Listener{db: db, token: token, sink: sink}
}

// Start opens the Gateway connection. It returns as soon as the session is
// connected; the session is closed when ctx is cancelled or Close is called.
func (l *Listener) Start(ctx context.Context) error {
	if l == nil || l.token == "" {
		return errors.New("DISCORD_BOT_TOKEN is not configured")
	}
	if l.sink == nil {
		return errors.New("discord gateway has no event sink")
	}

	session, err := discordgo.New("Bot " + l.token)
	if err != nil {
		return err
	}
	// GuildMessages is enough to know a message happened; MessageContent is
	// privileged and must be enabled in the Discord developer portal. Without
	// it, content is empty but the action still fires.
	session.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMessages |
		discordgo.IntentMessageContent
	session.AddHandler(l.handleMessage)

	if err := session.Open(); err != nil {
		return err
	}

	l.mu.Lock()
	l.session = session
	l.mu.Unlock()
	l.running.Store(true)

	go func() {
		<-ctx.Done()
		l.Close()
	}()
	log.Println("discord gateway listener started")
	return nil
}

// Healthy reports whether the Gateway session is open. It is used by the
// /health endpoint when Discord is configured.
func (l *Listener) Healthy() bool {
	return l != nil && l.running.Load()
}

// Close closes the Gateway session once, even if both the context and the
// caller request it.
func (l *Listener) Close() error {
	var err error
	l.once.Do(func() {
		l.running.Store(false)
		l.mu.Lock()
		session := l.session
		l.session = nil
		l.mu.Unlock()
		if session != nil {
			err = session.Close()
		}
	})
	return err
}

func (l *Listener) handleMessage(session *discordgo.Session, message *discordgo.MessageCreate) {
	if message == nil || message.Message == nil || l.db == nil {
		return
	}
	// Webhook messages include the ones posted by our own Send Discord message
	// reaction; ignoring them prevents an infinite trigger loop.
	if message.WebhookID != "" || (message.Author != nil && message.Author.Bot) {
		return
	}
	channelID, err := strconv.ParseInt(message.ChannelID, 10, 64)
	if err != nil || channelID == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	allowed, err := discordchannels.IsAllowed(ctx, l.db, channelID)
	if err != nil {
		log.Printf("discord gateway: channel allowlist lookup failed for %s", message.ChannelID)
		return
	}
	if !allowed {
		return
	}
	var serviceActive bool
	if err := l.db.WithContext(ctx).Table("services").
		Select("active").Where("LOWER(name) = LOWER(?)", serviceName).
		Row().Scan(&serviceActive); err != nil || !serviceActive {
		return
	}

	event := contracts.Event{
		Service:      serviceName,
		Type:         "message_create",
		DeliveryID:   message.ID,
		ResourceID:   message.ChannelID,
		ResourceName: channelName(session, message.ChannelID),
		Attributes: map[string]any{
			contracts.AttrAuthorID:       authorID(message),
			contracts.AttrAuthorName:     authorName(message),
			contracts.AttrGuildID:        message.GuildID,
			contracts.AttrGuildName:      guildName(session, message.GuildID),
			contracts.AttrMessageContent: message.Content,
		},
	}
	l.sink.Dispatch(event)
	// Never log message content or author details.
	log.Printf("discord gateway: queued message %s in channel %s", message.ID, message.ChannelID)
}

func authorID(message *discordgo.MessageCreate) string {
	if message.Author == nil {
		return ""
	}
	return message.Author.ID
}

func authorName(message *discordgo.MessageCreate) string {
	if message.Author == nil {
		return ""
	}
	return message.Author.Username
}

// guildName resolves the server name from the Gateway state, falling back to
// one REST call and finally to the guild id. It is used by the reaction to
// render "from <user> in <server>, #<channel>".
func guildName(session *discordgo.Session, guildID string) string {
	if session == nil || guildID == "" {
		return guildID
	}
	if guild, err := session.State.Guild(guildID); err == nil && guild != nil && guild.Name != "" {
		return guild.Name
	}
	if guild, err := session.Guild(guildID); err == nil && guild != nil && guild.Name != "" {
		_ = session.State.GuildAdd(guild)
		return guild.Name
	}
	return guildID
}

// channelName prefers the cached state and only falls back to one REST call.
// The channel id is used as the resource name if neither is available.
func channelName(session *discordgo.Session, channelID string) string {
	if session == nil {
		return channelID
	}
	if channel, err := session.State.Channel(channelID); err == nil && channel != nil && channel.Name != "" {
		return channel.Name
	}
	if channel, err := session.Channel(channelID); err == nil && channel != nil && channel.Name != "" {
		_ = session.State.ChannelAdd(channel)
		return channel.Name
	}
	return channelID
}
