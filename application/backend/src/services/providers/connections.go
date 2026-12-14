package providers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"main.go/contracts"
)

// Connection is the public representation of a connected service used by the
// frontend services page.
type Connection struct {
	Service     string `json:"service"`
	AccountName string `json:"account_name"`
}

func findConnections(db *gorm.DB, userID any) ([]Connection, error) {
	connections := make([]Connection, 0)
	err := db.Table("service_connections").
		Select("services.name AS service, service_connections.account_name").
		Joins("JOIN services ON services.id = service_connections.service_id").
		Where("service_connections.user_id = ?", userID).
		Scan(&connections).Error
	return connections, err
}

// GetConnections godoc
//
//	@Summary		List the user's service connections
//	@Description	Return the services connected by the current user, with their account name.
//	@Tags			services
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		Connection
//	@Failure		500	{object}	map[string]string
//	@Router			/services/connections [get]
func GetConnections(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")
		connections, err := findConnections(db, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, connections)
	}
}

var (
	ErrConnectionNotFound = errors.New("github connection not found")
	ErrTokenMissing       = errors.New("github access token is missing")
	ErrTokenExpired       = errors.New("github access token has expired")
)

// GitHubConnections implements contracts.ConnectionProvider for the
// service_connections table without exposing the GORM model to callers.
type GitHubConnections struct{}

func (GitHubConnections) Get(ctx context.Context, db *gorm.DB, userID uint, service string) (*contracts.Connection, error) {
	var connection ServiceConnection
	query := db.WithContext(ctx).
		Select("service_connections.*").
		Where("service_connections.user_id = ?", userID).
		Where("service_connections.service_id = (SELECT id FROM services WHERE name = ? LIMIT 1)", service).
		Order("service_connections.id DESC").
		First(&connection)
	if query.Error != nil {
		return nil, mapConnectionError(query.Error)
	}
	return toContract(&connection), nil
}

func (GitHubConnections) GetByID(ctx context.Context, db *gorm.DB, connectionID uint, service string) (*contracts.Connection, error) {
	var connection ServiceConnection
	query := db.WithContext(ctx).
		Select("service_connections.*").
		Where("service_connections.id = ?", connectionID).
		Where("service_connections.service_id = (SELECT id FROM services WHERE name = ? LIMIT 1)", service).
		First(&connection)
	if query.Error != nil {
		return nil, mapConnectionError(query.Error)
	}
	return toContract(&connection), nil
}

func (GitHubConnections) ValidToken(connection *contracts.Connection) (string, error) {
	if connection == nil || strings.TrimSpace(connection.Token) == "" {
		return "", contracts.ErrTokenMissing
	}
	if connection.ExpiresAt != nil && !connection.ExpiresAt.IsZero() && connection.ExpiresAt.Before(time.Now()) {
		return "", contracts.ErrTokenExpired
	}
	return connection.Token, nil
}

func toContract(connection *ServiceConnection) *contracts.Connection {
	return &contracts.Connection{
		ID:        connection.ID,
		UserID:    connection.UserID,
		Token:     connection.AccessToken,
		ExpiresAt: connection.TokenExpiresAt,
	}
}

func mapConnectionError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, ErrConnectionNotFound) {
		return contracts.ErrConnectionNotFound
	}
	return err
}

// GetGitHubConnection returns the newest GitHub connection of a user.
func GetGitHubConnection(ctx context.Context, db *gorm.DB, userID uint) (*ServiceConnection, error) {
	var connection ServiceConnection
	query := db.WithContext(ctx).
		Select("service_connections.*").
		Where("service_connections.user_id = ?", userID).
		Where("service_connections.service_id = (SELECT id FROM services WHERE name = ? LIMIT 1)", "GitHub").
		Order("service_connections.id DESC").
		First(&connection)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			return nil, ErrConnectionNotFound
		}
		return nil, query.Error
	}
	return &connection, nil
}

// GetGitHubConnectionByID returns a GitHub connection by its id. It is used
// by workers that start from a webhook subscription.
func GetGitHubConnectionByID(ctx context.Context, db *gorm.DB, connectionID uint) (*ServiceConnection, error) {
	var connection ServiceConnection
	query := db.WithContext(ctx).
		Select("service_connections.*").
		Where("service_connections.id = ?", connectionID).
		Where("service_connections.service_id = (SELECT id FROM services WHERE name = ? LIMIT 1)", "GitHub").
		First(&connection)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			return nil, ErrConnectionNotFound
		}
		return nil, query.Error
	}
	return &connection, nil
}

// ValidAccessToken checks that a stored OAuth token can still be used.
// GitHub OAuth Apps do not issue refresh tokens, so an expired token requires
// the user to reauthorize. The token is never logged or returned in a response.
func ValidAccessToken(connection *ServiceConnection) (string, error) {
	if connection == nil || strings.TrimSpace(connection.AccessToken) == "" {
		return "", ErrTokenMissing
	}
	if connection.TokenExpiresAt != nil && !connection.TokenExpiresAt.IsZero() &&
		connection.TokenExpiresAt.Before(time.Now()) {
		return "", ErrTokenExpired
	}
	return connection.AccessToken, nil
}
