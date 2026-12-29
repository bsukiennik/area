package guard

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestJwtGuardRejectsDisabledUser(t *testing.T) {
	t.Setenv("JWT_SECRET", "guard-test-secret")
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "guard.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, active BOOLEAN NOT NULL, role TEXT NOT NULL)`).Error; err != nil {
		t.Fatalf("create users: %v", err)
	}
	if err := db.Exec(`INSERT INTO users (id, active, role) VALUES (7, TRUE, 'user')`).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Email: "alice@area.com", Role: "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "7", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte("guard-test-secret"))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/me", JwtGuardWithDB(db), func(c *gin.Context) { c.Status(http.StatusOK) })
	call := func() int {
		req := httptest.NewRequest(http.MethodGet, "/me", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	if code := call(); code != http.StatusOK {
		t.Fatalf("active user status = %d, want 200", code)
	}
	if err := db.Exec(`UPDATE users SET active = FALSE WHERE id = 7`).Error; err != nil {
		t.Fatalf("disable user: %v", err)
	}
	if code := call(); code != http.StatusForbidden {
		t.Fatalf("disabled user status = %d, want 403", code)
	}
}
