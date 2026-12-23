package discordgateway

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/bwmarrin/discordgo"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/contracts"
	"main.go/services/discordchannels"
)

type recordingSink struct {
	events []contracts.Event
}

func (s *recordingSink) Dispatch(event contracts.Event) bool {
	s.events = append(s.events, event)
	return true
}

func gatewayDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "gateway.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&discordchannels.Subscription{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Exec(`CREATE TABLE services (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, active BOOLEAN NOT NULL DEFAULT TRUE)`).Error; err != nil {
		t.Fatalf("create services: %v", err)
	}
	if err := db.Exec(`INSERT INTO services (id, name, active) VALUES (1, 'Discord', TRUE)`).Error; err != nil {
		t.Fatalf("seed services: %v", err)
	}
	return db
}

func message(id, channelID string, author *discordgo.User, webhookID string) *discordgo.MessageCreate {
	return &discordgo.MessageCreate{Message: &discordgo.Message{
		ID: id, ChannelID: channelID, GuildID: "555", Content: "hello world",
		Author: author, WebhookID: webhookID,
	}}
}

func TestHandleMessageQueuesAllowedChannel(t *testing.T) {
	db := gatewayDB(t)
	if err := discordchannels.Add(context.Background(), db, 7, 555, 123, "general"); err != nil {
		t.Fatalf("allow channel: %v", err)
	}
	sink := &recordingSink{}
	listener := New(db, "unused-in-test", sink)

	// A nil session makes channelName fall back to the raw channel id; the
	// normalization and allowlist behaviour under test needs no network.
	listener.handleMessage(nil, message("m1", "123", &discordgo.User{ID: "u1", Username: "alice"}, ""))

	if len(sink.events) != 1 {
		t.Fatalf("dispatched %d events, want 1", len(sink.events))
	}
	event := sink.events[0]
	if event.Service != "Discord" || event.Type != "message_create" || event.DeliveryID != "m1" {
		t.Fatalf("unexpected event header: %+v", event)
	}
	if event.ResourceID != "123" || event.ResourceName != "123" {
		t.Fatalf("unexpected resource: %+v", event)
	}
	if event.Attributes[contracts.AttrAuthorID] != "u1" ||
		event.Attributes[contracts.AttrAuthorName] != "alice" ||
		event.Attributes[contracts.AttrGuildID] != "555" ||
		event.Attributes[contracts.AttrGuildName] != "555" ||
		event.Attributes[contracts.AttrMessageContent] != "hello world" {
		t.Fatalf("unexpected attributes: %+v", event.Attributes)
	}
}

func TestHandleMessageIgnoresBotsWebhooksAndUnlistedChannels(t *testing.T) {
	db := gatewayDB(t)
	if err := discordchannels.Add(context.Background(), db, 7, 555, 123, "general"); err != nil {
		t.Fatalf("allow channel: %v", err)
	}
	sink := &recordingSink{}
	listener := New(db, "unused-in-test", sink)

	bot := &discordgo.User{ID: "bot", Username: "area-bot", Bot: true}
	listener.handleMessage(nil, message("m1", "123", bot, ""))
	listener.handleMessage(nil, message("m2", "123", &discordgo.User{ID: "u1"}, "webhook"))
	listener.handleMessage(nil, message("m3", "999", &discordgo.User{ID: "u1"}, ""))

	if len(sink.events) != 0 {
		t.Fatalf("dispatched %d events, want 0", len(sink.events))
	}
}

func TestStartRequiresTokenAndSink(t *testing.T) {
	if err := New(nil, "", nil).Start(context.Background()); err == nil {
		t.Fatal("expected an error for a missing token")
	}
	if err := New(nil, "token", nil).Start(context.Background()); err == nil {
		t.Fatal("expected an error for a missing sink")
	}
}
