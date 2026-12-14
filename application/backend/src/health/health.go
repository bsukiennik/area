// Package health exposes a machine-readable health endpoint. Checks are
// named so a failing dependency can be identified without exposing secrets,
// connection strings or stack traces.
package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	checkTimeout = 500 * time.Millisecond
	databaseKey  = "database"
	statusOK     = "ok"
	statusError  = "error"
)

// Report is the health response. Status is aggregate; Dependencies maps each
// checked dependency to its own status.
type Report struct {
	Status       string            `json:"status"`
	Dependencies map[string]string `json:"dependencies"`
}

// Handler godoc
//
//	@Summary		Health check
//	@Description	Report the status of the application dependencies. No AREA authentication is required.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	Report
//	@Failure		503	{object}	Report
//	@Router			/health [get]
func Handler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), checkTimeout)
		defer cancel()

		report := Report{
			Status:       statusOK,
			Dependencies: map[string]string{databaseKey: statusOK},
		}
		if err := checkDatabase(ctx, db); err != nil {
			report.Status = statusError
			report.Dependencies[databaseKey] = statusError
			c.JSON(http.StatusServiceUnavailable, report)
			return
		}
		c.JSON(http.StatusOK, report)
	}
}

// checkDatabase runs a minimal query with a bounded context. The error is
// intentionally not surfaced to the caller.
func checkDatabase(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return gorm.ErrInvalidDB
	}
	var ok int
	return db.WithContext(ctx).Raw("SELECT 1").Row().Scan(&ok)
}
