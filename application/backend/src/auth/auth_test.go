package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const testSecret = "test-secret"

type userPayload struct {
	ID           uint   `json:"id"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	PasswordHash string `json:"password_hash"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  userPayload `json:"user"`
	Error string      `json:"error"`
}

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "auth.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.AutoMigrate(&User{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return db
}

func newTestRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/register", Register(db))
	router.POST("/login", Login(db))
	return router
}

func postJSON(t *testing.T, router *gin.Engine, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeResponse(t *testing.T, rec *httptest.ResponseRecorder) authResponse {
	t.Helper()

	var response authResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return response
}

func parseToken(t *testing.T, raw string) jwtClaims {
	t.Helper()

	claims := &jwtClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			t.Fatalf("unexpected signing algorithm %q", token.Method.Alg())
		}
		return []byte(testSecret), nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("parse token %q: valid=%v err=%v", raw, token != nil && token.Valid, err)
	}
	return *claims
}

func createUser(t *testing.T, db *gorm.DB, email, password string, active bool) User {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	user := User{Email: email, PasswordHash: string(hash), Active: active, Role: "user"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

func countUsers(t *testing.T, db *gorm.DB) int64 {
	t.Helper()

	var count int64
	if err := db.Model(&User{}).Count(&count).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	return count
}

func TestRegister(t *testing.T) {
	t.Run("creates a user and returns a valid token", func(t *testing.T) {
		t.Setenv("JWT_SECRET", testSecret)
		db := newTestDB(t)
		router := newTestRouter(db)

		rec := postJSON(t, router, "/register", `{"email":"alice@example.com","password":"supersecret"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusCreated, rec.Body.String())
		}

		response := decodeResponse(t, rec)
		if response.Token == "" {
			t.Fatal("expected a token in the response")
		}
		if response.User.ID == 0 || response.User.Email != "alice@example.com" || response.User.Role != "user" {
			t.Fatalf("unexpected user payload: %+v", response.User)
		}
		if response.User.PasswordHash != "" {
			t.Fatal("password hash must never be serialized")
		}

		var stored User
		if err := db.Where("email = ?", "alice@example.com").First(&stored).Error; err != nil {
			t.Fatalf("find registered user: %v", err)
		}
		if stored.ID != response.User.ID || !stored.Active || stored.Role != "user" {
			t.Fatalf("unexpected stored user: %+v", stored)
		}
		if stored.PasswordHash == "supersecret" {
			t.Fatal("password was stored in plaintext")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("supersecret")); err != nil {
			t.Fatalf("stored hash does not match password: %v", err)
		}

		claims := parseToken(t, response.Token)
		if claims.Subject != strconv.FormatUint(uint64(stored.ID), 10) {
			t.Errorf("subject = %q, want %d", claims.Subject, stored.ID)
		}
		if claims.Email != stored.Email || claims.Role != stored.Role {
			t.Errorf("unexpected claims: %+v", claims)
		}
		if claims.ExpiresAt == nil {
			t.Fatal("token has no expiry")
		}
		if ttl := time.Until(claims.ExpiresAt.Time); ttl < 23*time.Hour || ttl > 25*time.Hour {
			t.Errorf("token ttl = %v, want about 24h", ttl)
		}
	})

	t.Run("rejects invalid payloads", func(t *testing.T) {
		tests := map[string]string{
			"malformed JSON":   `{`,
			"missing email":    `{"password":"supersecret"}`,
			"invalid email":    `{"email":"not-an-email","password":"supersecret"}`,
			"missing password": `{"email":"alice@example.com"}`,
		}
		for name, body := range tests {
			t.Run(name, func(t *testing.T) {
				db := newTestDB(t)
				rec := postJSON(t, newTestRouter(db), "/register", body)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
				}
				if got := countUsers(t, db); got != 0 {
					t.Fatalf("created %d users for an invalid request", got)
				}
			})
		}
	})

	t.Run("rejects duplicate email", func(t *testing.T) {
		db := newTestDB(t)
		router := newTestRouter(db)
		body := `{"email":"alice@example.com","password":"supersecret"}`

		if rec := postJSON(t, router, "/register", body); rec.Code != http.StatusCreated {
			t.Fatalf("first registration status = %d; body = %s", rec.Code, rec.Body.String())
		}
		rec := postJSON(t, router, "/register", body)
		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusConflict, rec.Body.String())
		}
		if got := countUsers(t, db); got != 1 {
			t.Fatalf("user count = %d, want 1", got)
		}
	})

	t.Run("returns 500 when the database is unavailable", func(t *testing.T) {
		db := newTestDB(t)
		if err := db.Migrator().DropTable(&User{}); err != nil {
			t.Fatalf("drop table: %v", err)
		}

		rec := postJSON(t, newTestRouter(db), "/register", `{"email":"alice@example.com","password":"supersecret"}`)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusInternalServerError, rec.Body.String())
		}
	})
}

func TestLogin(t *testing.T) {
	t.Run("returns a valid token for correct credentials", func(t *testing.T) {
		t.Setenv("JWT_SECRET", testSecret)
		db := newTestDB(t)
		user := createUser(t, db, "alice@example.com", "supersecret", true)

		rec := postJSON(t, newTestRouter(db), "/login", `{"email":"alice@example.com","password":"supersecret"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}

		response := decodeResponse(t, rec)
		if response.Token == "" {
			t.Fatal("expected a token in the response")
		}
		if response.User.ID != user.ID || response.User.Email != user.Email || response.User.Role != user.Role {
			t.Fatalf("unexpected user payload: %+v", response.User)
		}
		if response.User.PasswordHash != "" {
			t.Fatal("password hash must never be serialized")
		}

		claims := parseToken(t, response.Token)
		if claims.Subject != strconv.FormatUint(uint64(user.ID), 10) || claims.Email != user.Email {
			t.Errorf("unexpected claims: %+v", claims)
		}
	})

	t.Run("rejects wrong password and unknown email", func(t *testing.T) {
		tests := map[string]string{
			"wrong password": `{"email":"alice@example.com","password":"wrongpassword"}`,
			"unknown email":  `{"email":"nobody@example.com","password":"supersecret"}`,
		}
		for name, body := range tests {
			t.Run(name, func(t *testing.T) {
				db := newTestDB(t)
				createUser(t, db, "alice@example.com", "supersecret", true)

				rec := postJSON(t, newTestRouter(db), "/login", body)
				if rec.Code != http.StatusUnauthorized {
					t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
				}
				if decodeResponse(t, rec).Token != "" {
					t.Fatal("must not issue a token for invalid credentials")
				}
			})
		}
	})

	t.Run("rejects a disabled account", func(t *testing.T) {
		db := newTestDB(t)
		createUser(t, db, "alice@example.com", "supersecret", false)

		rec := postJSON(t, newTestRouter(db), "/login", `{"email":"alice@example.com","password":"supersecret"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusForbidden, rec.Body.String())
		}
	})

	t.Run("rejects an unparseable stored hash", func(t *testing.T) {
		db := newTestDB(t)
		if err := db.Create(&User{Email: "alice@example.com", PasswordHash: "not-a-bcrypt-hash", Active: true, Role: "user"}).Error; err != nil {
			t.Fatalf("create user: %v", err)
		}

		rec := postJSON(t, newTestRouter(db), "/login", `{"email":"alice@example.com","password":"supersecret"}`)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
		}
	})

	t.Run("rejects invalid payloads", func(t *testing.T) {
		tests := map[string]string{
			"malformed JSON":   `{`,
			"missing email":    `{"password":"supersecret"}`,
			"invalid email":    `{"email":"not-an-email","password":"supersecret"}`,
			"missing password": `{"email":"alice@example.com"}`,
		}
		for name, body := range tests {
			t.Run(name, func(t *testing.T) {
				db := newTestDB(t)
				rec := postJSON(t, newTestRouter(db), "/login", body)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusBadRequest, rec.Body.String())
				}
			})
		}
	})

	t.Run("returns 500 when the database is unavailable", func(t *testing.T) {
		db := newTestDB(t)
		if err := db.Migrator().DropTable(&User{}); err != nil {
			t.Fatalf("drop table: %v", err)
		}

		rec := postJSON(t, newTestRouter(db), "/login", `{"email":"alice@example.com","password":"supersecret"}`)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusInternalServerError, rec.Body.String())
		}
	})
}
