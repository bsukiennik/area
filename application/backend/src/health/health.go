// Package health exposes a machine-readable health endpoint. Checks are
// named so a failing dependency can be identified without exposing secrets,
// connection strings or stack traces.
package health

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	// checkTimeout bounds every individual check. Checks run in parallel, so
	// /health answers in well under one second even when a dependency hangs.
	checkTimeout    = 250 * time.Millisecond
	databaseKey     = "database"
	workerKey       = "hook_worker"
	gatewayKey      = "discord_gateway"
	githubOAuthKey  = "github_oauth"
	discordOAuthKey = "discord_oauth"
	statusOK        = "ok"
	statusError     = "error"
	statusDegraded  = "degraded"
)

// Check is one named dependency probe. Required failures turn the aggregate
// status into an error (HTTP 503); optional failures are reported as degraded
// without making the whole service unhealthy.
type Check struct {
	Name     string
	Required bool
	Probe    func(context.Context) error
}

// Report is the health response. Status is aggregate; Dependencies maps each
// checked dependency to its own status.
type Report struct {
	Status       string            `json:"status"`
	Dependencies map[string]string `json:"dependencies"`
}

// Handler godoc
//
//	@Summary		Health check
//	@Description	Report the status of each application dependency. Required failures produce 503; optional third-party providers are reported as degraded. No AREA authentication is required.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	Report
//	@Failure		503	{object}	Report
//	@Router			/health [get]
func Handler(checks ...Check) gin.HandlerFunc {
	return func(c *gin.Context) {
		type result struct {
			status string
		}
		results := make([]result, len(checks))
		var wg sync.WaitGroup
		for i, check := range checks {
			wg.Add(1)
			go func(i int, check Check) {
				defer wg.Done()
				ctx, cancel := context.WithTimeout(c.Request.Context(), checkTimeout)
				defer cancel()

				status := statusOK
				if check.Probe == nil || check.Probe(ctx) != nil {
					if check.Required {
						status = statusError
					} else {
						status = statusDegraded
					}
				}
				results[i] = result{status: status}
			}(i, check)
		}
		wg.Wait()

		report := Report{
			Status:       statusOK,
			Dependencies: make(map[string]string, len(checks)),
		}
		for i, check := range checks {
			report.Dependencies[check.Name] = results[i].status
			if results[i].status == statusError {
				report.Status = statusError
			}
		}

		if report.Status == statusError {
			c.JSON(http.StatusServiceUnavailable, report)
			return
		}
		c.JSON(http.StatusOK, report)
	}
}
