package services

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct {
	ID        uint      `json:"id" gorm:"column:id;primaryKey"`
	Name      string    `json:"name" gorm:"column:name"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

func (Service) TableName() string {
	return "services"
}

// GetServices godoc
//
//	@Summary		List services
//	@Description	Return all available external services.
//	@Tags			services
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		Service	"Available services"
//	@Failure		500	{object}	map[string]string
//	@Router			/services [get]
func GetServices(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		services := make([]Service, 0)
		if err := db.Find(&services).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, services)
	}
}
