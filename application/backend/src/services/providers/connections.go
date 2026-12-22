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

// GitHubConnections implements contracts.ConnectionProvider for the
// service_connections table without exposing the GORM model to callers.
type GitHubConnections struct{}

// ServiceConnections is the service-agnostic name for the same provider. It
// resolves connections by service name, so GitHub, Discord and future services
// share one implementation.
type ServiceConnections = GitHubConnections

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
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return contracts.ErrConnectionNotFound
	}
	return err
}
