package reactions

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/contracts"
	"main.go/services"
	"main.go/services/discordapi"
	"main.go/services/discordwebhooks"
	"main.go/services/providers"
)

func reactionDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "reaction.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&services.Service{}, &providers.ServiceConnection{}, &discordwebhooks.Webhook{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	for _, statement := range []string{
		`CREATE TABLE actions (id INTEGER PRIMARY KEY, name TEXT NOT NULL, service_id INTEGER NOT NULL)`,
		`CREATE TABLE workflows (id INTEGER PRIMARY KEY, owner_id INTEGER NOT NULL, action_id INTEGER NOT NULL)`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("seed catalog: %v", err)
		}
	}
	githubService := services.Service{Name: "GitHub"}
	if err := db.Create(&githubService).Error; err != nil {
		t.Fatalf("seed GitHub service: %v", err)
	}
	if err := db.Exec(`INSERT INTO actions (id, name, service_id) VALUES (1, 'On pull request', ?)`, githubService.ID).Error; err != nil {
		t.Fatalf("seed action: %v", err)
	}
	if err := db.Exec(`INSERT INTO workflows (id, owner_id, action_id) VALUES (1, 7, 1)`).Error; err != nil {
		t.Fatalf("seed workflow: %v", err)
	}
	discordService := services.Service{Name: "Discord"}
	if err := db.Create(&discordService).Error; err != nil {
		t.Fatalf("seed service: %v", err)
	}
	connection := providers.ServiceConnection{
		UserID: 7, ServiceID: discordService.ID, ExternalAccountID: "1",
		AccountName: "user", AccessToken: "oauth-token",
	}
	if err := db.Create(&connection).Error; err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	return db
}

func TestSendMessagePostsToStoredWebhook(t *testing.T) {
	db := reactionDB(t)
	if err := discordwebhooks.Save(context.Background(), db, 1, 123456789012345678, "general", 987654321098765432, "webhook-token"); err != nil {
		t.Fatalf("seed webhook: %v", err)
	}

	var body struct {
		Content         string `json:"content"`
		AllowedMentions struct {
			Parse []string `json:"parse"`
		} `json:"allowed_mentions"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/webhooks/987654321098765432/webhook-token" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "" {
			t.Error("reaction must not send a bot token to execute a webhook")
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
		}
		_, _ = w.Write([]byte(`{"id":"1"}`))
	}))
	defer server.Close()

	handler := NewSendMessage(db, discordapi.New(time.Second, server.URL))
	if handler.Name() != SendMessageName {
		t.Fatalf("Name = %q", handler.Name())
	}
	rc := contracts.ReactionContext{
		WorkflowID: 1,
		Event: contracts.Event{
			Service:      "GitHub",
			Type:         "pull_request",
			ResourceName: "alice/repo",
		},
	}
	if err := handler.Execute(context.Background(), rc); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if body.Content != "AREA - New action : On pull request triggered by service GitHub" {
		t.Fatalf("content = %q", body.Content)
	}
	if body.AllowedMentions.Parse == nil || len(body.AllowedMentions.Parse) != 0 {
		t.Fatalf("allowed_mentions.parse = %v, want empty", body.AllowedMentions.Parse)
	}
}

func TestSendMessageForDiscordMessage(t *testing.T) {
	db := reactionDB(t)
	if err := discordwebhooks.Save(context.Background(), db, 1, 123456789012345678, "general", 987654321098765432, "webhook-token"); err != nil {
		t.Fatalf("seed webhook: %v", err)
	}
	var body struct {
		Content string `json:"content"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	handler := NewSendMessage(db, discordapi.New(time.Second, server.URL))
	rc := contracts.ReactionContext{
		WorkflowID: 1,
		Event: contracts.Event{
			Service:      "Discord",
			Type:         "message_create",
			ResourceName: "general",
			Attributes: map[string]any{
				contracts.AttrAuthorName: "alice",
				contracts.AttrGuildID:    "555",
				contracts.AttrGuildName:  "My Server",
			},
		},
	}
	if err := handler.Execute(context.Background(), rc); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	want := "AREA - new message from alice in My Server, #general"
	if body.Content != want {
		t.Fatalf("content = %q, want %q", body.Content, want)
	}
}

func TestSendMessageCollapsesNewlines(t *testing.T) {
	content := messageFor(contracts.Event{Service: "GitHub", Type: "push"},
		"On new\ncommit", "Git\nHub")
	if strings.ContainsAny(content, "\r\n") {
		t.Fatalf("message contains a newline: %q", content)
	}
	if content != "AREA - New action : On new commit triggered by service Git Hub" {
		t.Fatalf("content = %q", content)
	}
}

func TestSendMessageWithoutWebhookMakesNoRequest(t *testing.T) {
	db := reactionDB(t)
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	handler := NewSendMessage(db, discordapi.New(time.Second, server.URL))
	err := handler.Execute(context.Background(), contracts.ReactionContext{WorkflowID: 1})
	if err == nil || !strings.Contains(err.Error(), "no Discord webhook") {
		t.Fatalf("error = %v, want a missing webhook error", err)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Fatalf("discord was called %d times without a webhook", got)
	}
}

func TestSendMessageFallsBackToEventWhenCatalogMissing(t *testing.T) {
	content := messageFor(contracts.Event{Service: "GitHub", Type: "push"}, "", "")
	if content != "AREA - New action : push triggered by service GitHub" {
		t.Fatalf("content = %q", content)
	}
}
