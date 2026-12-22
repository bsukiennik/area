package webhooks

import (
	"context"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/contracts"
	"main.go/services/discordchannels"
)

func TestDiscordSubscriptionsForEvent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "discord-subscriptions.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&discordchannels.Subscription{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := discordchannels.Add(context.Background(), db, 7, 555, 123, "general"); err != nil {
		t.Fatalf("allow channel: %v", err)
	}
	if err := discordchannels.Add(context.Background(), db, 9, 555, 123, "general"); err != nil {
		t.Fatalf("allow channel for second user: %v", err)
	}

	event := contracts.Event{Service: "Discord", Type: "message_create", ResourceID: "123"}
	rows, err := subscriptionsForEvent(context.Background(), db, event)
	if err != nil {
		t.Fatalf("subscriptionsForEvent: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("found %d subscriptions, want 2", len(rows))
	}
	seen := map[uint]bool{}
	for _, row := range rows {
		seen[row.ServiceConnectionID] = true
		if row.RepositoryID != 123 || row.RepositoryName != "general" {
			t.Fatalf("unexpected subscription: %+v", row)
		}
	}
	if !seen[7] || !seen[9] {
		t.Fatalf("unexpected owners: %+v", seen)
	}

	rows, err = subscriptionsForEvent(context.Background(), db,
		contracts.Event{Service: "Discord", Type: "message_create", ResourceID: "999"})
	if err != nil || len(rows) != 0 {
		t.Fatalf("unlisted channel returned %d rows, %v", len(rows), err)
	}
}
