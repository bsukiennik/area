package guard

import (
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type Claims struct {
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

func ParseToken(raw string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(os.Getenv("JWT_SECRET")), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}

	return claims, nil
}

// authenticate validates the bearer JWT and, when db is provided, re-checks
// that the account is still present and active. It sets the context fields and
// aborts the request on failure, returning false. It does NOT call c.Next().
func authenticate(c *gin.Context, db *gorm.DB) bool {
	parts := strings.Fields(c.GetHeader("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return false
	}

	claims, err := ParseToken(parts[1])
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return false
	}

	if db != nil {
		id, err := strconv.ParseUint(claims.Subject, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
			return false
		}
		var active bool
		var role string
		err = db.Table("users").Select("active, role").Where("id = ?", id).Row().Scan(&active, &role)
		if err != nil || !active {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "account is disabled"})
			return false
		}
		// The database role is authoritative so a demoted administrator
		// loses access without waiting for their JWT to expire.
		claims.Role = role
	}

	c.Set("claims", claims)
	c.Set("user_id", claims.Subject)
	c.Set("email", claims.Email)
	c.Set("role", claims.Role)
	return true
}

func JwtGuard() gin.HandlerFunc {
	return JwtGuardWithDB(nil)
}

// JwtGuardWithDB validates the JWT and, when db is provided, re-checks that the
// account is still active, so disabling a user invalidates existing tokens.
func JwtGuardWithDB(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if authenticate(c, db) {
			c.Next()
		}
	}
}

// AdminGuard protects the administration area: a valid, active JWT whose role
// is admin is required; normal users are refused with 403.
func AdminGuard(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !authenticate(c, db) {
			return
		}
		if c.GetString("role") != "admin" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "administrator role required"})
			return
		}
		c.Next()
	}
}
