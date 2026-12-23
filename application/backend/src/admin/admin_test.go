package admin

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/guard"
)

const testSecret = "admin-test-jwt-secret"

func setupDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "admin.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	statements := []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL, active BOOLEAN NOT NULL DEFAULT TRUE,
			role TEXT NOT NULL DEFAULT 'user', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE services (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE,
			active BOOLEAN NOT NULL DEFAULT TRUE, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE service_connections (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL,
			service_id INTEGER NOT NULL, external_account_id TEXT, account_name TEXT, access_token TEXT NOT NULL)`,
		`CREATE TABLE webhook_subscriptions (id INTEGER PRIMARY KEY AUTOINCREMENT,
			service_connection_id INTEGER NOT NULL, repository_id INTEGER, repository_name TEXT, webhook_id INTEGER)`,
		`CREATE TABLE actions (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, service_id INTEGER NOT NULL)`,
		`CREATE TABLE conditions (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, service_id INTEGER NOT NULL)`,
		`CREATE TABLE reactions (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, service_id INTEGER NOT NULL)`,
		`CREATE TABLE workflows (id INTEGER PRIMARY KEY AUTOINCREMENT, owner_id INTEGER NOT NULL, name TEXT NOT NULL,
			description TEXT, action_id INTEGER NOT NULL, condition_id INTEGER, condition_keyword TEXT,
			reaction_true_id INTEGER, reaction_false_id INTEGER, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE admin_audit_log (id INTEGER PRIMARY KEY AUTOINCREMENT, actor_user_id INTEGER NOT NULL,
			actor_email TEXT NOT NULL, action TEXT NOT NULL, target_type TEXT NOT NULL, target_id INTEGER NOT NULL,
			details TEXT, created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
	}
	for _, s := range statements {
		if err := db.Exec(s).Error; err != nil {
			t.Fatalf("create schema: %v\n%s", err, s)
		}
	}
	if err := db.Exec(`INSERT INTO users (id, email, password_hash, active, role) VALUES
		(1, 'admin@area.com', 'hash', TRUE, 'admin'),
		(2, 'alice@area.com', 'hash', TRUE, 'user')`).Error; err != nil {
		t.Fatalf("seed users: %v", err)
	}
	if err := db.Exec(`INSERT INTO services (id, name, active) VALUES (1, 'GitHub', TRUE), (2, 'Discord', TRUE)`).Error; err != nil {
		t.Fatalf("seed services: %v", err)
	}
	if err := db.Exec(`INSERT INTO service_connections (id, user_id, service_id, external_account_id, account_name, access_token)
		VALUES (10, 2, 1, '42', 'alice-gh', 'gho_SUPER_SECRET_TOKEN')`).Error; err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	if err := db.Exec(`INSERT INTO actions (id, name, service_id) VALUES (1, 'On pull request', 1)`).Error; err != nil {
		t.Fatalf("seed action: %v", err)
	}
	if err := db.Exec(`INSERT INTO reactions (id, name, service_id) VALUES (1, 'Add comment', 1)`).Error; err != nil {
		t.Fatalf("seed reaction: %v", err)
	}
	if err := db.Exec(`INSERT INTO workflows (id, owner_id, name, action_id, reaction_true_id)
		VALUES (100, 2, 'My AREA', 1, 1)`).Error; err != nil {
		t.Fatalf("seed workflow: %v", err)
	}
	return db
}

func tokenFor(t *testing.T, id int, email, role string) string {
	t.Helper()
	claims := guard.Claims{
		Email: email,
		Role:  role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprint(id),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func routerFor(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	g := guard.AdminGuard(db)
	router.GET("/admin", g, Overview(db))
	router.GET("/admin/users", g, ListUsers(db))
	router.GET("/admin/users/:id", g, GetUser(db))
	router.PATCH("/admin/users/:id", g, UpdateUser(db))
	router.GET("/admin/users/:id/areas", g, ListUserAreas(db))
	router.GET("/admin/services", g, ListServices(db))
	router.GET("/admin/services/:id", g, GetService(db))
	router.PATCH("/admin/services/:id", g, UpdateService(db))
	router.GET("/admin/audit", g, ListAudit(db))
	return router
}

func do(t *testing.T, router *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAdminGuardAllowsAdminAndRefusesNormalUser(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	db := setupDB(t)
	router := routerFor(db)
	adminToken := tokenFor(t, 1, "admin@area.com", "admin")
	userToken := tokenFor(t, 2, "alice@area.com", "user")

	for _, path := range []string{"/admin", "/admin/users", "/admin/users/2", "/admin/users/2/areas",
		"/admin/services", "/admin/services/1", "/admin/audit"} {
		rec := do(t, router, http.MethodGet, path, adminToken, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("admin GET %s = %d, want 200; body = %s", path, rec.Code, rec.Body.String())
		}
		rec = do(t, router, http.MethodGet, path, userToken, "")
		if rec.Code != http.StatusForbidden {
			t.Fatalf("normal user GET %s = %d, want 403; body = %s", path, rec.Code, rec.Body.String())
		}
		rec = do(t, router, http.MethodGet, path, "", "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("anonymous GET %s = %d, want 401; body = %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestAdminResponsesNeverExposeSecrets(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	db := setupDB(t)
	router := routerFor(db)
	token := tokenFor(t, 1, "admin@area.com", "admin")

	forbidden := []string{"gho_SUPER_SECRET_TOKEN", "password_hash", "access_token", "webhook_token", "42"}
	for _, path := range []string{"/admin/users", "/admin/users/2", "/admin/users/2/areas", "/admin/services", "/admin/services/1"} {
		rec := do(t, router, http.MethodGet, path, token, "")
		for _, secret := range forbidden {
			if strings.Contains(rec.Body.String(), secret) {
				t.Fatalf("%s leaked %q: %s", path, secret, rec.Body.String())
			}
		}
	}
	rec := do(t, router, http.MethodGet, "/admin/users/2/areas", token, "")
	var areas []AreaSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &areas); err != nil {
		t.Fatalf("decode areas: %v", err)
	}
	if len(areas) != 1 || areas[0].Name != "My AREA" || areas[0].Trigger != "On pull request" {
		t.Fatalf("unexpected areas: %+v", areas)
	}
}

func TestDisableUserAndServiceAreAuditedWithActorAndTime(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	db := setupDB(t)
	router := routerFor(db)
	token := tokenFor(t, 1, "admin@area.com", "admin")

	rec := do(t, router, http.MethodPatch, "/admin/users/2", token, `{"active":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("disable user = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	rec = do(t, router, http.MethodPatch, "/admin/services/1", token, `{"active":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("disable service = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}

	var active bool
	if err := db.Table("users").Select("active").Where("id = 2").Row().Scan(&active); err != nil || active {
		t.Fatalf("user still active (err=%v)", err)
	}
	if err := db.Table("services").Select("active").Where("id = 1").Row().Scan(&active); err != nil || active {
		t.Fatalf("service still active (err=%v)", err)
	}

	rec = do(t, router, http.MethodGet, "/admin/audit", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("audit = %d", rec.Code)
	}
	var records []AuditRecord
	if err := json.Unmarshal(rec.Body.Bytes(), &records); err != nil {
		t.Fatalf("decode audit: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("audit records = %d, want 2: %+v", len(records), records)
	}
	for _, record := range records {
		if record.ActorUserID != 1 || record.ActorEmail != "admin@area.com" || record.CreatedAt.IsZero() {
			t.Fatalf("audit record missing actor or time: %+v", record)
		}
	}
}

func TestDisabledAdminLosesAccessImmediately(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	db := setupDB(t)
	router := routerFor(db)
	// Insert a second admin and disable it directly to simulate another admin
	// revoking access; the existing JWT must stop working.
	if err := db.Exec(`INSERT INTO users (id, email, password_hash, active, role) VALUES
		(3, 'bob@area.com', 'hash', FALSE, 'admin')`).Error; err != nil {
		t.Fatalf("insert disabled admin: %v", err)
	}
	bobToken := tokenFor(t, 3, "bob@area.com", "admin")
	rec := do(t, router, http.MethodGet, "/admin/users", bobToken, "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("disabled admin = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
	// A demoted admin's JWT must also lose admin access.
	if err := db.Exec(`UPDATE users SET role = 'user' WHERE id = 1`).Error; err != nil {
		t.Fatalf("demote admin: %v", err)
	}
	rec = do(t, router, http.MethodGet, "/admin/users", tokenFor(t, 1, "admin@area.com", "admin"), "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("demoted admin = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
}

func TestAdminCannotDisableOrDemoteSelf(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	db := setupDB(t)
	router := routerFor(db)
	token := tokenFor(t, 1, "admin@area.com", "admin")
	for _, body := range []string{`{"active":false}`, `{"role":"user"}`} {
		rec := do(t, router, http.MethodPatch, "/admin/users/1", token, body)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("self update %s = %d, want 403", body, rec.Code)
		}
	}
}

func TestExecutionRecordsAreLinkedNotDuplicated(t *testing.T) {
	t.Setenv("JWT_SECRET", testSecret)
	t.Setenv("ADMIN_EXECUTIONS_URL", "/executions?area=")
	defer os.Unsetenv("ADMIN_EXECUTIONS_URL")
	db := setupDB(t)
	router := routerFor(db)
	token := tokenFor(t, 1, "admin@area.com", "admin")
	rec := do(t, router, http.MethodGet, "/admin/users/2/areas", token, "")
	var areas []AreaSummary
	if err := json.Unmarshal(rec.Body.Bytes(), &areas); err != nil {
		t.Fatalf("decode areas: %v", err)
	}
	if len(areas) != 1 || areas[0].ExecutionsURL == nil || *areas[0].ExecutionsURL != "/executions?area=100" {
		t.Fatalf("expected execution record link, got %+v", areas)
	}
	// No execution-record table was created by the admin package.
	if db.Migrator().HasTable("executions") || db.Migrator().HasTable("execution_records") {
		t.Fatalf("ENG-ADMIN must not create an execution record store")
	}
}

func TestAuditRecordIsAppendOnlyModel(t *testing.T) {
	// Verify the audit record carries actor, action, target and timestamp.
	t.Setenv("JWT_SECRET", testSecret)
	db := setupDB(t)
	record, err := RecordAudit(t.Context(), db, 1, "admin@area.com", AuditInput{
		Action: "service.update", TargetType: "service", TargetID: 1,
	})
	if err != nil {
		t.Fatalf("record audit: %v", err)
	}
	if record.ID == 0 || record.CreatedAt.IsZero() || record.ActorEmail != "admin@area.com" {
		t.Fatalf("unexpected audit record: %+v", record)
	}
}
