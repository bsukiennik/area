package discordapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testBotToken   = "discord-bot-secret"
	testWebhookTok = "webhook-secret-token"
	testChannelID  = "123456789012345678"
	testWebhookID  = "987654321098765432"
)

func TestGetChannelAndCreateWebhook(t *testing.T) {
	var createBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bot "+testBotToken {
			t.Errorf("authorization = %q", got)
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/channels/"+testChannelID:
			_, _ = w.Write([]byte(`{"id":"` + testChannelID + `","name":"general","guild_id":"555"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/channels/"+testChannelID+"/webhooks":
			if err := json.NewDecoder(r.Body).Decode(&createBody); err != nil {
				t.Errorf("decode create body: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"` + testWebhookID + `","token":"` + testWebhookTok + `","channel_id":"` + testChannelID + `","guild_id":"555"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := New(time.Second, server.URL)
	channel, err := client.GetChannel(context.Background(), testBotToken, testChannelID)
	if err != nil {
		t.Fatalf("GetChannel: %v", err)
	}
	if channel.ID != 123456789012345678 || channel.Name != "general" || channel.GuildID != 555 {
		t.Fatalf("unexpected channel: %+v", channel)
	}

	hook, err := client.CreateWebhook(context.Background(), testBotToken, testChannelID, "AREA")
	if err != nil {
		t.Fatalf("CreateWebhook: %v", err)
	}
	if hook.ID != 987654321098765432 || hook.Token != testWebhookTok || hook.ChannelID != channel.ID {
		t.Fatalf("unexpected webhook: %+v", hook)
	}
	if createBody["name"] != "AREA" {
		t.Fatalf("create body = %v", createBody)
	}
}

func TestExecuteWebhook(t *testing.T) {
	var body executeWebhookRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("execute must not send a bot token")
		}
		if r.URL.Path != "/webhooks/"+testWebhookID+"/"+testWebhookTok {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("wait") != "true" {
			t.Errorf("wait = %q", r.URL.Query().Get("wait"))
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode execute body: %v", err)
		}
		_, _ = w.Write([]byte(`{"id":"1"}`))
	}))
	defer server.Close()

	client := New(time.Second, server.URL)
	if err := client.ExecuteWebhook(context.Background(), testWebhookID, testWebhookTok, "AREA · push on alice/repo"); err != nil {
		t.Fatalf("ExecuteWebhook: %v", err)
	}
	if body.Content != "AREA · push on alice/repo" {
		t.Fatalf("content = %q", body.Content)
	}
	if body.AllowedMentions.Parse == nil || len(body.AllowedMentions.Parse) != 0 {
		t.Fatalf("allowed_mentions.parse = %v, want empty non-nil slice", body.AllowedMentions.Parse)
	}
}

func TestExecuteWebhookSanitizesContent(t *testing.T) {
	var body executeWebhookRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	client := New(time.Second, server.URL)
	if err := client.ExecuteWebhook(context.Background(), testWebhookID, testWebhookTok, strings.Repeat("x", 2500)); err != nil {
		t.Fatalf("ExecuteWebhook: %v", err)
	}
	if len(body.Content) != 2000 {
		t.Fatalf("content length = %d, want 2000", len(body.Content))
	}
}

func TestErrorsNeverExposeCredentials(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":50013,"message":"missing access for ` + testBotToken + `"}`))
	}))
	defer server.Close()

	client := New(time.Second, server.URL)
	_, err := client.GetChannel(context.Background(), testBotToken, testChannelID)
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), testBotToken) {
		t.Fatalf("bot token leaked in error: %s", err.Error())
	}
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("error = %v, want a 403 APIError", err)
	}
}

func TestInvalidSnowflakesAreRejected(t *testing.T) {
	client := New(time.Second, "http://127.0.0.1:1")
	if _, err := client.GetChannel(context.Background(), testBotToken, "../evil"); err == nil {
		t.Fatal("expected an invalid channel id error")
	}
	if err := client.ExecuteWebhook(context.Background(), "bad", testWebhookTok, "hello"); err == nil {
		t.Fatal("expected an invalid webhook id error")
	}
	if err := client.ExecuteWebhook(context.Background(), testWebhookID, testWebhookTok, "   "); err == nil {
		t.Fatal("expected an empty content error")
	}
}
