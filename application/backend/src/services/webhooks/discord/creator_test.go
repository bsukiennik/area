package discord

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/contracts"
	"main.go/services"
	"main.go/services/discordapi"
	"main.go/services/discordwebhooks"
	"main.go/services/providers"
	"main.go/services/webhooks"
)

const (
	creatorChannelID  = "123456789012345678"
	creatorWebhookID  = "987654321098765432"
	creatorWebhookTok = "webhook-secret-token"
	creatorBotToken   = "bot-secret-token"
)

func creatorDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "discord.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&services.Service{}, &providers.ServiceConnection{}, &discordwebhooks.Webhook{}, &webhooks.WebhookSubscription{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := db.Create(&services.Service{Name: "Discord"}).Error; err != nil {
		t.Fatalf("seed Discord service: %v", err)
	}
	return db
}

func creatorConnection(t *testing.T, db *gorm.DB, userID uint) providers.ServiceConnection {
	t.Helper()
	var discordService services.Service
	if err := db.Where("name = ?", "Discord").First(&discordService).Error; err != nil {
		t.Fatalf("find service: %v", err)
	}
	connection := providers.ServiceConnection{
		UserID: userID, ServiceID: discordService.ID, ExternalAccountID: "1",
		AccountName: "user", AccessToken: "user-oauth-token",
	}
	if err := db.Create(&connection).Error; err != nil {
		t.Fatalf("create connection: %v", err)
	}
	return connection
}

func creatorInput() contracts.CreateInput {
	return contracts.CreateInput{
		Target:     creatorChannelID,
		Events:     []string{messageEvent},
		Attributes: map[string]any{"connection_id": "7"},
	}
}

func TestCreatorValidate(t *testing.T) {
	creator := NewCreator(nil, nil, creatorBotToken)
	if err := creator.Validate(creatorInput()); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if creator.Service() != "Discord" {
		t.Fatalf("Service = %q", creator.Service())
	}

	tests := map[string]contracts.CreateInput{
		"non numeric channel": {Target: "../evil", Events: []string{messageEvent}},
		"empty channel":       {Target: "", Events: []string{messageEvent}},
		"no events":           {Target: creatorChannelID, Events: []string{}},
		"unsupported event":   {Target: creatorChannelID, Events: []string{"pull_request"}},
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if err := creator.Validate(input); err == nil {
				t.Fatal("expected a validation error")
			}
		})
	}
}

func TestCreatorResolveAndCreate(t *testing.T) {
	db := creatorDB(t)
	connection := creatorConnection(t, db, 7)

	var createBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bot "+creatorBotToken {
			t.Errorf("authorization = %q", got)
		}
		switch r.URL.Path {
		case "/channels/" + creatorChannelID:
			_, _ = w.Write([]byte(`{"id":"` + creatorChannelID + `","name":"general","guild_id":"555"}`))
		case "/channels/" + creatorChannelID + "/webhooks":
			if err := json.NewDecoder(r.Body).Decode(&createBody); err != nil {
				t.Errorf("decode: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"` + creatorWebhookID + `","token":"` + creatorWebhookTok + `","channel_id":"` + creatorChannelID + `","guild_id":"555"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	creator := NewCreator(discordapi.New(time.Second, server.URL), db, creatorBotToken)
	input := creatorInput()
	input.Attributes["connection_id"] = strconv.FormatUint(uint64(connection.ID), 10)
	resource, err := creator.Resolve(context.Background(), "unused-user-token", input)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if resource.ID != 123456789012345678 || resource.Name != "general" {
		t.Fatalf("unexpected resource: %+v", resource)
	}

	created, err := creator.Create(context.Background(), "unused-user-token", input, resource)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != creatorWebhookID || created.ResourceID != resource.ID || created.ResourceName != "general" {
		t.Fatalf("unexpected created webhook: %+v", created)
	}
	if !created.Active || len(created.Events) != 1 || created.Events[0] != messageEvent {
		t.Fatalf("unexpected webhook details: %+v", created)
	}
	if createBody["name"] != webhookName {
		t.Fatalf("webhook name = %v", createBody["name"])
	}

	var stored discordwebhooks.Webhook
	if err := db.Where("webhook_id = ?", created.ID).First(&stored).Error; err != nil {
		t.Fatalf("find stored webhook: %v", err)
	}
	if stored.Token != creatorWebhookTok || stored.ServiceConnectionID != connection.ID || stored.ChannelID != resource.ID {
		t.Fatalf("unexpected stored webhook: %+v", stored)
	}
}

func TestCreatorMapsDiscordErrors(t *testing.T) {
	tests := map[string]struct {
		status int
		kind   contracts.ErrorKind
	}{
		"forbidden": {http.StatusForbidden, contracts.KindForbidden},
		"not found": {http.StatusNotFound, contracts.KindNotFound},
		"bad token": {http.StatusUnauthorized, contracts.KindUnauthorized},
		"bad name":  {http.StatusBadRequest, contracts.KindBadRequest},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/channels/"+creatorChannelID {
					_, _ = w.Write([]byte(`{"id":"` + creatorChannelID + `","name":"general"}`))
					return
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(`{"message":"request rejected"}`))
			}))
			defer server.Close()

			db := creatorDB(t)
			creator := NewCreator(discordapi.New(time.Second, server.URL), db, creatorBotToken)
			resource, err := creator.Resolve(context.Background(), "", creatorInput())
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			_, err = creator.Create(context.Background(), "", creatorInput(), resource)
			creatorErr, ok := err.(*contracts.CreatorError)
			if !ok {
				t.Fatalf("error = %v, want CreatorError", err)
			}
			if creatorErr.Kind != tt.kind {
				t.Fatalf("kind = %v, want %v", creatorErr.Kind, tt.kind)
			}
		})
	}
}

func TestCreatorRejectsDuplicateChannel(t *testing.T) {
	db := creatorDB(t)
	if err := discordwebhooks.Save(context.Background(), db, 7, 123456789012345678, "general", 1, "token"); err != nil {
		t.Fatalf("seed webhook: %v", err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"` + creatorWebhookID + `","token":"` + creatorWebhookTok + `"}`))
	}))
	defer server.Close()

	creator := NewCreator(discordapi.New(time.Second, server.URL), db, creatorBotToken)
	_, err := creator.Create(context.Background(), "", creatorInput(), contracts.Resource{ID: 123456789012345678, Name: "general"})
	creatorErr, ok := err.(*contracts.CreatorError)
	if !ok || creatorErr.Kind != contracts.KindConflict {
		t.Fatalf("error = %v, want a conflict", err)
	}
}

// TestCreateRouteUsesConnectionID proves the generic create core injects the
// authenticated connection id and never accepts a client-supplied one.
func TestCreateRouteUsesConnectionID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := creatorDB(t)
	creatorConnection(t, db, 7)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"` + creatorChannelID + `","name":"general","token":"` + creatorWebhookTok + `"}`))
	}))
	defer server.Close()

	registry := webhooks.NewRegistry()
	registry.Register(nil, NewCreator(discordapi.New(time.Second, server.URL), db, creatorBotToken))
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", "7"); c.Next() })
	router.POST("/services/discord/webhooks", webhooks.CreateDiscordWebhook(webhooks.NewService(db, registry, providers.ServiceConnections{})))

	body := `{"target":"` + creatorChannelID + `","events":["message"],"connection_id":"999"}`
	req := httptest.NewRequest(http.MethodPost, "/services/discord/webhooks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var stored discordwebhooks.Webhook
	if err := db.First(&stored).Error; err != nil {
		t.Fatalf("find stored webhook: %v", err)
	}
	var connection providers.ServiceConnection
	if err := db.First(&connection, stored.ServiceConnectionID).Error; err != nil {
		t.Fatalf("find connection: %v", err)
	}
	if connection.UserID != 7 {
		t.Fatalf("webhook was stored for user %d, want 7", connection.UserID)
	}
}
