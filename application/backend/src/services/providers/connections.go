package providers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Connection struct {
	Service string `json:"service"`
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
