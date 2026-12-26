package webhooks

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/contracts"
	"main.go/services/providers"
)

type recordingReaction struct {
	name  string
	calls []contracts.ReactionContext
	err   error
}

func (h *recordingReaction) Name() string { return h.name }

func (h *recordingReaction) Execute(_ context.Context, rc contracts.ReactionContext) error {
	h.calls = append(h.calls, rc)
	return h.err
}

func newWorkerDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "worker.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.Exec(`CREATE TABLE services (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE, active BOOLEAN NOT NULL DEFAULT TRUE)`).Error; err != nil {
		t.Fatalf("create services: %v", err)
	}
	if err := db.Exec(`INSERT INTO services (id, name, active) VALUES (1, 'GitHub', TRUE)`).Error; err != nil {
		t.Fatalf("seed services: %v", err)
	}
	if err := db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, active BOOLEAN NOT NULL DEFAULT TRUE)`).Error; err != nil {
		t.Fatalf("create users: %v", err)
	}
	if err := db.Exec(`INSERT INTO users (id, active) VALUES (7, TRUE)`).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}
	if err := db.AutoMigrate(&providers.ServiceConnection{}, &WebhookSubscription{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	connection := &providers.ServiceConnection{
		UserID: 7, ServiceID: 1, ExternalAccountID: "1",
		AccountName: "alice", AccessToken: createTestToken,
	}
	if err := db.Create(connection).Error; err != nil {
		t.Fatalf("create connection: %v", err)
	}
	if err := db.Create(&WebhookSubscription{
		ServiceConnectionID: connection.ID,
		RepositoryID:        123,
		RepositoryName:      "alice/repo",
		WebhookID:           456,
	}).Error; err != nil {
		t.Fatalf("create subscription: %v", err)
	}
	return db
}

func workerEvent() contracts.Event {
	return contracts.Event{
		Service: "GitHub", Type: "pull_request", DeliveryID: "delivery-1",
		ResourceID: "123", ResourceName: "alice/repo",
		Attributes: map[string]any{
			contracts.AttrPullRequestNumber: 42,
			contracts.AttrBaseRef:           "main",
		},
	}
}

func matchingReaction() WorkflowMatcher {
	return func(_ context.Context, _ *gorm.DB, service string, ownerID int64, _ contracts.Event) ([]contracts.Match, error) {
		if service != "GitHub" || ownerID != 7 {
			return nil, errors.New("unexpected matcher input")
		}
		return []contracts.Match{{WorkflowID: 10, ReactionName: "Add comment"}}, nil
	}
}

func TestWorkerDispatchesSelectedReaction(t *testing.T) {
	db := newWorkerDB(t)
	handler := &recordingReaction{name: "Add comment"}
	worker := NewWorker(db, providers.GitHubConnections{}, matchingReaction(), ReactionRegistry{handler.Name(): handler})
	worker.handle(context.Background(), workerEvent())

	if len(handler.calls) != 1 {
		t.Fatalf("reaction calls = %d, want 1", len(handler.calls))
	}
	rc := handler.calls[0]
	if rc.Token != createTestToken || rc.Event.ResourceName != "alice/repo" {
		t.Fatalf("unexpected reaction context: %+v", rc)
	}
	if rc.Attributes[contracts.AttrPullRequestNumber] != 42 || rc.WorkflowID != 10 {
		t.Fatalf("unexpected reaction metadata: %+v", rc)
	}
}

func TestWorkerSkipsWhenNothingShouldRun(t *testing.T) {
	tests := map[string]struct {
		matcher   WorkflowMatcher
		mutateDB  func(*testing.T, *gorm.DB)
		wantCalls int
	}{
		"no matches": {
			matcher: func(context.Context, *gorm.DB, string, int64, contracts.Event) ([]contracts.Match, error) {
				return nil, nil
			},
		},
		"unknown reaction": {
			matcher: func(context.Context, *gorm.DB, string, int64, contracts.Event) ([]contracts.Match, error) {
				return []contracts.Match{{WorkflowID: 10, ReactionName: "Unknown"}}, nil
			},
		},
		"missing connection": {
			matcher: matchingReaction(),
			mutateDB: func(t *testing.T, db *gorm.DB) {
				if err := db.Exec(`DELETE FROM service_connections`).Error; err != nil {
					t.Fatalf("delete connections: %v", err)
				}
			},
		},
		"expired token": {
			matcher: matchingReaction(),
			mutateDB: func(t *testing.T, db *gorm.DB) {
				expired := time.Now().Add(-time.Hour)
				if err := db.Exec(`UPDATE service_connections SET token_expires_at = ?`, expired).Error; err != nil {
					t.Fatalf("expire token: %v", err)
				}
			},
		},
		"other service": {
			matcher: func(context.Context, *gorm.DB, string, int64, contracts.Event) ([]contracts.Match, error) {
				return []contracts.Match{{WorkflowID: 10, ReactionName: "Add comment"}}, nil
			},
			mutateDB: func(t *testing.T, db *gorm.DB) {
				if err := db.Exec(`UPDATE services SET name = 'Discord'`).Error; err != nil {
					t.Fatalf("rename service: %v", err)
				}
			},
		},
		"service disabled by admin": {
			matcher: matchingReaction(),
			mutateDB: func(t *testing.T, db *gorm.DB) {
				if err := db.Exec(`UPDATE services SET active = FALSE`).Error; err != nil {
					t.Fatalf("disable service: %v", err)
				}
			},
		},
		"owner disabled by admin": {
			matcher: matchingReaction(),
			mutateDB: func(t *testing.T, db *gorm.DB) {
				if err := db.Exec(`UPDATE users SET active = FALSE WHERE id = 7`).Error; err != nil {
					t.Fatalf("disable user: %v", err)
				}
			},
		},
		"matcher error": {
			matcher: func(context.Context, *gorm.DB, string, int64, contracts.Event) ([]contracts.Match, error) {
				return nil, errors.New("matcher failed")
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			db := newWorkerDB(t)
			if tt.mutateDB != nil {
				tt.mutateDB(t, db)
			}
			handler := &recordingReaction{name: "Add comment"}
			worker := NewWorker(db, providers.GitHubConnections{}, tt.matcher, ReactionRegistry{handler.Name(): handler})
			worker.handle(context.Background(), workerEvent())
			if len(handler.calls) != tt.wantCalls {
				t.Fatalf("reaction calls = %d, want %d", len(handler.calls), tt.wantCalls)
			}
		})
	}
}

func TestWorkerDeduplicatesWorkflowAcrossSubscriptions(t *testing.T) {
	db := newWorkerDB(t)
	connection := &providers.ServiceConnection{
		UserID: 7, ServiceID: 1, ExternalAccountID: "2",
		AccountName: "alice", AccessToken: "gho_second_token",
	}
	if err := db.Create(connection).Error; err != nil {
		t.Fatalf("create second connection: %v", err)
	}
	if err := db.Create(&WebhookSubscription{
		ServiceConnectionID: connection.ID,
		RepositoryID:        123,
		RepositoryName:      "alice/repo",
		WebhookID:           457,
	}).Error; err != nil {
		t.Fatalf("create second subscription: %v", err)
	}

	handler := &recordingReaction{name: "Add comment"}
	worker := NewWorker(db, providers.GitHubConnections{}, matchingReaction(), ReactionRegistry{handler.Name(): handler})
	worker.handle(context.Background(), workerEvent())

	if len(handler.calls) != 1 {
		t.Fatalf("reaction calls = %d, want 1", len(handler.calls))
	}
}
