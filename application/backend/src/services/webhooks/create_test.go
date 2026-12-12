package webhooks

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/contracts"
	"main.go/services"
	"main.go/services/githubapi"
	"main.go/services/providers"
	githubadapter "main.go/services/webhooks/github"
)

const (
	createTestToken   = "gho_create_test_token"
	createTestWebhook = "https://example.ngrok-free.app/webhooks/github"
	createTestRepo    = `{"id":123,"full_name":"alice/repo"}`
	createdHook       = `{"id":456,"active":true,"events":["push","pull_request"],"url":"https://api.github.com/repos/alice/repo/hooks/456"}`
)

func newCreateTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "webhooks.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(&services.Service{}, &providers.ServiceConnection{}, &WebhookSubscription{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	if err := db.Create(&services.Service{Name: "GitHub"}).Error; err != nil {
		t.Fatalf("seed GitHub service: %v", err)
	}
	return db
}

func createConnection(t *testing.T, db *gorm.DB, userID uint, expiry *time.Time) *providers.ServiceConnection {
	t.Helper()
	var service services.Service
	if err := db.Where("name = ?", "GitHub").First(&service).Error; err != nil {
		t.Fatalf("find GitHub service: %v", err)
	}
	connection := &providers.ServiceConnection{
		UserID:            userID,
		ServiceID:         service.ID,
		ExternalAccountID: "1",
		AccountName:       "alice",
		AccessToken:       createTestToken,
		TokenExpiresAt:    expiry,
	}
	if err := db.Create(connection).Error; err != nil {
		t.Fatalf("create connection: %v", err)
	}
	return connection
}

func newCreateRouter(db *gorm.DB, client *githubapi.Client, cfg githubadapter.Config, userID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	registry := NewRegistry()
	registry.Register(nil, githubadapter.NewCreator(client, cfg.WebhookURL, cfg.WebhookSecret))
	service := NewService(db, registry, providers.GitHubConnections{})
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Next()
	})
	router.POST("/services/github/webhooks", CreateGithubWebhook(service))
	return router
}

func createTestConfig() githubadapter.Config {
	return githubadapter.Config{
		WebhookURL:    createTestWebhook,
		WebhookSecret: testWebhookSecret,
		APIURL:        "https://api.github.com",
	}
}

func postCreateRequest(router *gin.Engine, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/services/github/webhooks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

const validCreateBody = `{"owner":"alice","repo":"repo","events":["push","pull_request"]}`

func TestCreateGithubWebhook(t *testing.T) {
	t.Run("creates and persists a webhook", func(t *testing.T) {
		db := newCreateTestDB(t)
		connection := createConnection(t, db, 1, nil)

		var hookConfig struct {
			URL         string `json:"url"`
			ContentType string `json:"content_type"`
			Secret      string `json:"secret"`
		}
		var apiCalls int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&apiCalls, 1)
			if got := r.Header.Get("Authorization"); got != "Bearer "+createTestToken {
				t.Errorf("authorization = %q", got)
			}
			switch r.URL.Path {
			case "/repos/alice/repo":
				_, _ = w.Write([]byte(createTestRepo))
			case "/repos/alice/repo/hooks":
				var body struct {
					Config json.RawMessage `json:"config"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode hook request: %v", err)
				}
				if err := json.Unmarshal(body.Config, &hookConfig); err != nil {
					t.Errorf("decode hook config: %v", err)
				}
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(createdHook))
			default:
				t.Errorf("unexpected path %s", r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer server.Close()

		client := githubapi.New(time.Second, server.URL, "")
		rec := postCreateRequest(newCreateRouter(db, client, createTestConfig(), "1"), validCreateBody)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		var response createWebhookResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if response.WebhookID != 456 || response.RepositoryID != 123 || response.RepositoryName != "alice/repo" {
			t.Fatalf("unexpected response: %+v", response)
		}
		if !response.Active || len(response.Events) != 2 {
			t.Fatalf("unexpected hook details: %+v", response)
		}
		if strings.Contains(rec.Body.String(), createTestToken) || strings.Contains(rec.Body.String(), testWebhookSecret) {
			t.Fatal("credentials leaked in the response")
		}
		if hookConfig.URL != createTestWebhook || hookConfig.Secret != testWebhookSecret || hookConfig.ContentType != "json" {
			t.Fatalf("unexpected hook config sent to GitHub: %+v", hookConfig)
		}
		if got := atomic.LoadInt32(&apiCalls); got != 2 {
			t.Fatalf("github api calls = %d, want 2", got)
		}

		var subscription WebhookSubscription
		if err := db.Where("webhook_id = ?", 456).First(&subscription).Error; err != nil {
			t.Fatalf("find persisted webhook: %v", err)
		}
		if subscription.ServiceConnectionID != connection.ID || subscription.RepositoryID != 123 {
			t.Fatalf("unexpected subscription: %+v", subscription)
		}
		if subscription.RepositoryName != "alice/repo" || subscription.ID == 0 {
			t.Fatalf("unexpected subscription data: %+v", subscription)
		}
	})

	t.Run("reports insufficient GitHub permissions", func(t *testing.T) {
		db := newCreateTestDB(t)
		createConnection(t, db, 1, nil)

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/repos/alice/repo" {
				_, _ = w.Write([]byte(createTestRepo))
				return
			}
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"Resource not accessible by integration"}`))
		}))
		defer server.Close()

		client := githubapi.New(time.Second, server.URL, "")
		rec := postCreateRequest(newCreateRouter(db, client, createTestConfig(), "1"), validCreateBody)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusForbidden, rec.Body.String())
		}
		var count int64
		db.Model(&WebhookSubscription{}).Count(&count)
		if count != 0 {
			t.Fatal("webhook was persisted despite a permission error")
		}
	})

	t.Run("rejects a missing GitHub connection", func(t *testing.T) {
		db := newCreateTestDB(t)
		var apiCalls int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			atomic.AddInt32(&apiCalls, 1)
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		client := githubapi.New(time.Second, server.URL, "")
		rec := postCreateRequest(newCreateRouter(db, client, createTestConfig(), "1"), validCreateBody)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
		if got := atomic.LoadInt32(&apiCalls); got != 0 {
			t.Fatalf("github was called %d times without a connection", got)
		}
	})

	t.Run("does not use a connection belonging to another user", func(t *testing.T) {
		db := newCreateTestDB(t)
		createConnection(t, db, 2, nil)

		client := githubapi.New(time.Second, "http://127.0.0.1:1", "")
		rec := postCreateRequest(newCreateRouter(db, client, createTestConfig(), "1"), validCreateBody)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})

	t.Run("requires reauthorization for an expired token", func(t *testing.T) {
		db := newCreateTestDB(t)
		expired := time.Now().Add(-time.Hour)
		createConnection(t, db, 1, &expired)

		client := githubapi.New(time.Second, "http://127.0.0.1:1", "")
		rec := postCreateRequest(newCreateRouter(db, client, createTestConfig(), "1"), validCreateBody)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "reauthorize") {
			t.Fatalf("response should ask for reauthorization: %s", rec.Body.String())
		}
	})

	t.Run("prevents duplicate webhooks", func(t *testing.T) {
		db := newCreateTestDB(t)
		connection := createConnection(t, db, 1, nil)
		db.Create(&WebhookSubscription{
			ServiceConnectionID: connection.ID,
			RepositoryID:        123,
			RepositoryName:      "alice/repo",
			WebhookID:           999,
		})

		var apiCalls int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			atomic.AddInt32(&apiCalls, 1)
			_, _ = w.Write([]byte(createTestRepo))
		}))
		defer server.Close()

		client := githubapi.New(time.Second, server.URL, "")
		rec := postCreateRequest(newCreateRouter(db, client, createTestConfig(), "1"), validCreateBody)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusConflict, rec.Body.String())
		}
		if got := atomic.LoadInt32(&apiCalls); got != 1 {
			t.Fatalf("github api calls = %d, want 1 (repository lookup only)", got)
		}
		var count int64
		db.Model(&WebhookSubscription{}).Count(&count)
		if count != 1 {
			t.Fatalf("subscription count = %d, want 1", count)
		}
	})

	t.Run("validates request parameters", func(t *testing.T) {
		tests := map[string]string{
			"unsupported event": `{"owner":"alice","repo":"repo","events":["watch"]}`,
			"empty events":      `{"owner":"alice","repo":"repo","events":[]}`,
			"duplicate event":   `{"owner":"alice","repo":"repo","events":["push","push"]}`,
			"invalid owner":     `{"owner":"../evil","repo":"repo","events":["push"]}`,
			"invalid repo":      `{"owner":"alice","repo":"a/b","events":["push"]}`,
			"path traversal":    `{"owner":"alice","repo":"..","events":["push"]}`,
			"missing repo":      `{"owner":"alice","events":["push"]}`,
			"malformed JSON":    `{`,
		}
		for name, body := range tests {
			t.Run(name, func(t *testing.T) {
				db := newCreateTestDB(t)
				createConnection(t, db, 1, nil)
				client := githubapi.New(time.Second, "http://127.0.0.1:1", "")
				rec := postCreateRequest(newCreateRouter(db, client, createTestConfig(), "1"), body)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
				}
			})
		}
	})

	t.Run("reports a missing repository", func(t *testing.T) {
		db := newCreateTestDB(t)
		createConnection(t, db, 1, nil)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
		}))
		defer server.Close()

		client := githubapi.New(time.Second, server.URL, "")
		rec := postCreateRequest(newCreateRouter(db, client, createTestConfig(), "1"), validCreateBody)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})
}

// fakeCreator and fakeConnectionProvider prove the create path works for a
// service other than GitHub without changing the webhooks core.
type fakeCreator struct{}

func (fakeCreator) Service() string { return "Calendar" }

func (fakeCreator) Validate(input contracts.CreateInput) error {
	if len(input.Events) == 0 {
		return errors.New("at least one event is required")
	}
	return nil
}

func (fakeCreator) Resolve(context.Context, string, contracts.CreateInput) (contracts.Resource, error) {
	return contracts.Resource{ID: 999, Name: "calendar/primary"}, nil
}

func (fakeCreator) Create(_ context.Context, _ string, input contracts.CreateInput, resource contracts.Resource) (contracts.CreatedWebhook, error) {
	return contracts.CreatedWebhook{
		ID: "789", ResourceID: resource.ID, ResourceName: resource.Name,
		Events: input.Events, Active: true,
	}, nil
}

type fakeConnectionProvider struct{}

func (fakeConnectionProvider) Get(_ context.Context, _ *gorm.DB, _ uint, service string) (*contracts.Connection, error) {
	if service != "Calendar" {
		return nil, contracts.ErrConnectionNotFound
	}
	return &contracts.Connection{ID: 1, UserID: 1, Service: service, Token: "calendar-token"}, nil
}

func (fakeConnectionProvider) GetByID(_ context.Context, _ *gorm.DB, id uint, _ string) (*contracts.Connection, error) {
	return &contracts.Connection{ID: id, UserID: 1, Token: "calendar-token"}, nil
}

func (fakeConnectionProvider) ValidToken(c *contracts.Connection) (string, error) {
	if c == nil || c.Token == "" {
		return "", contracts.ErrTokenMissing
	}
	return c.Token, nil
}

func TestCreateWebhookForAnotherService(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "other-service.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(&WebhookSubscription{}); err != nil {
		t.Fatalf("migrate subscriptions: %v", err)
	}

	gin.SetMode(gin.TestMode)
	registry := NewRegistry()
	registry.Register(nil, fakeCreator{})
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "1")
		c.Next()
	})
	router.POST("/services/:service/webhooks", CreateWebhook(NewService(db, registry, fakeConnectionProvider{})))

	req := httptest.NewRequest(http.MethodPost, "/services/calendar/webhooks",
		strings.NewReader(`{"target":"calendar/primary","events":["event.created"]}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var subscription WebhookSubscription
	if err := db.Where("webhook_id = ?", 789).First(&subscription).Error; err != nil {
		t.Fatalf("find persisted subscription: %v", err)
	}
	if subscription.RepositoryID != 999 || subscription.RepositoryName != "calendar/primary" {
		t.Fatalf("unexpected subscription: %+v", subscription)
	}
}
