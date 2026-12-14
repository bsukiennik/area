package providers

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newConnectionsDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "connections.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.Exec(`CREATE TABLE services (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE)`).Error; err != nil {
		t.Fatalf("create services: %v", err)
	}
	if err := db.Exec(`INSERT INTO services (id, name) VALUES (1, 'GitHub')`).Error; err != nil {
		t.Fatalf("seed services: %v", err)
	}
	if err := db.AutoMigrate(&ServiceConnection{}); err != nil {
		t.Fatalf("migrate connections: %v", err)
	}
	return db
}

func TestGetGitHubConnection(t *testing.T) {
	db := newConnectionsDB(t)
	first := &ServiceConnection{UserID: 7, ServiceID: 1, AccessToken: "gho_first"}
	if err := db.Create(first).Error; err != nil {
		t.Fatalf("create first connection: %v", err)
	}
	second := &ServiceConnection{UserID: 7, ServiceID: 1, AccessToken: "gho_second"}
	if err := db.Create(second).Error; err != nil {
		t.Fatalf("create second connection: %v", err)
	}

	connection, err := GetGitHubConnection(context.Background(), db, 7)
	if err != nil {
		t.Fatalf("GetGitHubConnection: %v", err)
	}
	if connection.ID != second.ID {
		t.Fatalf("connection id = %d, want newest %d", connection.ID, second.ID)
	}

	byID, err := GetGitHubConnectionByID(context.Background(), db, first.ID)
	if err != nil || byID.ID != first.ID {
		t.Fatalf("GetGitHubConnectionByID = %+v, %v", byID, err)
	}

	if _, err := GetGitHubConnection(context.Background(), db, 8); !errors.Is(err, ErrConnectionNotFound) {
		t.Fatalf("error = %v, want ErrConnectionNotFound", err)
	}
	if _, err := GetGitHubConnectionByID(context.Background(), db, 999); !errors.Is(err, ErrConnectionNotFound) {
		t.Fatalf("error = %v, want ErrConnectionNotFound", err)
	}
}

func TestValidAccessToken(t *testing.T) {
	connection := &ServiceConnection{AccessToken: "gho_valid"}
	token, err := ValidAccessToken(connection)
	if err != nil || token != "gho_valid" {
		t.Fatalf("token = %q, err = %v", token, err)
	}

	if _, err := ValidAccessToken(&ServiceConnection{}); !errors.Is(err, ErrTokenMissing) {
		t.Fatalf("error = %v, want ErrTokenMissing", err)
	}

	expired := time.Now().Add(-time.Hour)
	if _, err := ValidAccessToken(&ServiceConnection{AccessToken: "gho_old", TokenExpiresAt: &expired}); !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("error = %v, want ErrTokenExpired", err)
	}

	// GitHub tokens without an expiry are valid.
	zero := time.Time{}
	if _, err := ValidAccessToken(&ServiceConnection{AccessToken: "gho_valid", TokenExpiresAt: &zero}); err != nil {
		t.Fatalf("zero expiry should be valid: %v", err)
	}
}
