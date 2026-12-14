package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "health.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	return db
}

func request(t *testing.T, db *gorm.DB) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/health", Handler(db))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) Report {
	t.Helper()
	var report Report
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return report
}

func TestHealthOK(t *testing.T) {
	rec := request(t, newDB(t))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	report := decode(t, rec)
	if report.Status != statusOK || report.Dependencies[databaseKey] != statusOK {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestHealthDatabaseFailure(t *testing.T) {
	db := newDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	rec := request(t, db)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
	}
	report := decode(t, rec)
	if report.Status != statusError || report.Dependencies[databaseKey] != statusError {
		t.Fatalf("unexpected report: %+v", report)
	}
	for _, forbidden := range []string{"DATABASE_URL", "postgres://", "sql:", "panic"} {
		if strings.Contains(rec.Body.String(), forbidden) {
			t.Fatalf("response leaks %q: %s", forbidden, rec.Body.String())
		}
	}
}
