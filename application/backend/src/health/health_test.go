package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func okServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	return server
}

func request(t *testing.T, checks ...Check) (*httptest.ResponseRecorder, time.Duration) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/health", Handler(checks...))
	rec := httptest.NewRecorder()
	start := time.Now()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	return rec, time.Since(start)
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) Report {
	t.Helper()
	var report Report
	if err := json.Unmarshal(rec.Body.Bytes(), &report); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return report
}

func assertNoLeaks(t *testing.T, body string) {
	t.Helper()
	for _, forbidden := range []string{
		"DATABASE_URL", "postgres://", "sql:", "GITHUB_SECRET",
		"DISCORD_BOT_TOKEN", "panic", "stack trace",
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("response leaks %q: %s", forbidden, body)
		}
	}
}

func testOptions(t *testing.T) Options {
	t.Helper()
	github := okServer(t)
	discord := okServer(t)
	return Options{
		DB:            newDB(t),
		WorkerHealthy: func() bool { return true },
		GitHubAPIURL:  github.URL,
		DiscordAPIURL: discord.URL,
	}
}

func TestHealthOK(t *testing.T) {
	rec, elapsed := request(t, DefaultChecks(testOptions(t))...)
	if elapsed >= time.Second {
		t.Fatalf("health took %s, want < 1s", elapsed)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	report := decode(t, rec)
	want := map[string]string{
		databaseKey:     statusOK,
		workerKey:       statusOK,
		githubOAuthKey:  statusOK,
		discordOAuthKey: statusOK,
	}
	if report.Status != statusOK || len(report.Dependencies) != len(want) {
		t.Fatalf("unexpected report: %+v", report)
	}
	for key, status := range want {
		if report.Dependencies[key] != status {
			t.Errorf("dependencies[%q] = %q, want %q", key, report.Dependencies[key], status)
		}
	}
	assertNoLeaks(t, rec.Body.String())
}

func TestHealthDatabaseFailure(t *testing.T) {
	opts := testOptions(t)
	sqlDB, err := opts.DB.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	rec, elapsed := request(t, DefaultChecks(opts)...)
	if elapsed >= time.Second {
		t.Fatalf("health took %s, want < 1s", elapsed)
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusServiceUnavailable, rec.Body.String())
	}
	report := decode(t, rec)
	if report.Status != statusError || report.Dependencies[databaseKey] != statusError {
		t.Fatalf("unexpected report: %+v", report)
	}
	if report.Dependencies[workerKey] != statusOK {
		t.Fatalf("worker should still be ok: %+v", report.Dependencies)
	}
	assertNoLeaks(t, rec.Body.String())
}

func TestHealthWorkerFailure(t *testing.T) {
	opts := testOptions(t)
	opts.WorkerHealthy = func() bool { return false }

	rec, _ := request(t, DefaultChecks(opts)...)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body = %s", rec.Code, rec.Body.String())
	}
	report := decode(t, rec)
	if report.Status != statusError || report.Dependencies[workerKey] != statusError {
		t.Fatalf("unexpected report: %+v", report)
	}
	assertNoLeaks(t, rec.Body.String())
}

func TestHealthGatewayRequiredWhenConfigured(t *testing.T) {
	opts := testOptions(t)
	opts.DiscordConfigured = true
	opts.GatewayHealthy = func() bool { return false }

	rec, _ := request(t, DefaultChecks(opts)...)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body = %s", rec.Code, rec.Body.String())
	}
	report := decode(t, rec)
	if report.Status != statusError || report.Dependencies[gatewayKey] != statusError {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestHealthOAuthProvidersAreOptional(t *testing.T) {
	opts := testOptions(t)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer bad.Close()
	opts.GitHubAPIURL = bad.URL
	opts.DiscordAPIURL = bad.URL

	rec, _ := request(t, DefaultChecks(opts)...)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	report := decode(t, rec)
	if report.Status != statusOK ||
		report.Dependencies[githubOAuthKey] != statusDegraded ||
		report.Dependencies[discordOAuthKey] != statusDegraded {
		t.Fatalf("unexpected report: %+v", report)
	}
	assertNoLeaks(t, rec.Body.String())
}

func TestHealthChecksAreBounded(t *testing.T) {
	opts := testOptions(t)
	hanging := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer hanging.Close()
	opts.GitHubAPIURL = hanging.URL
	opts.DiscordAPIURL = hanging.URL

	rec, elapsed := request(t, DefaultChecks(opts)...)
	if elapsed >= time.Second {
		t.Fatalf("health took %s, want < 1s", elapsed)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	report := decode(t, rec)
	if report.Dependencies[githubOAuthKey] != statusDegraded ||
		report.Dependencies[discordOAuthKey] != statusDegraded {
		t.Fatalf("unexpected report: %+v", report)
	}
	assertNoLeaks(t, rec.Body.String())
}
