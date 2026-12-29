package services

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Service struct {
	ID        uint      `json:"id" gorm:"column:id;primaryKey"`
	Name      string    `json:"name" gorm:"column:name"`
	Active    bool      `json:"active" gorm:"column:active;default:true"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at"`
}

// ActiveByName reports whether a catalog service is enabled. A service with no
// catalog row (an ad-hoc connector registered by an extension) is not disabled.
func ActiveByName(db *gorm.DB, name string) (bool, error) {
	if !db.Migrator().HasTable("services") {
		return true, nil
	}
	var active bool
	err := db.Table("services").Select("active").Where("LOWER(name) = LOWER(?)", name).Row().Scan(&active)
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, gorm.ErrRecordNotFound) {
		return true, nil
	}
	return active, err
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
