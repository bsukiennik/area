package health

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"gorm.io/gorm"
)

const (
	defaultGitHubAPI  = "https://api.github.com"
	defaultDiscordAPI = "https://discord.com/api/v10"
)

// Options configures the default dependency checks wired by main.go.
type Options struct {
	DB                *gorm.DB
	WorkerHealthy     func() bool
	GatewayHealthy    func() bool
	DiscordConfigured bool
	GitHubAPIURL      string
	DiscordAPIURL     string
}

// DefaultChecks returns the checks required by SYS-HEALTH:
// database and the hook worker are required; the Discord Gateway is required
// only when configured; third-party OAuth APIs are reported separately as
// optional (degraded) probes without any credentials attached.
func DefaultChecks(opts Options) []Check {
	checks := []Check{
		DatabaseCheck(opts.DB),
		LivenessCheck(workerKey, true, opts.WorkerHealthy),
	}
	if opts.DiscordConfigured {
		checks = append(checks, LivenessCheck(gatewayKey, true, opts.GatewayHealthy))
	}
	checks = append(checks,
		HTTPCheck(githubOAuthKey, false, valueOr(opts.GitHubAPIURL, defaultGitHubAPI)),
		HTTPCheck(discordOAuthKey, false, valueOr(opts.DiscordAPIURL, defaultDiscordAPI)),
	)
	return checks
}

// DatabaseCheck runs a minimal bounded query. The underlying error is never
// surfaced in the health response.
func DatabaseCheck(db *gorm.DB) Check {
	return Check{
		Name:     databaseKey,
		Required: true,
		Probe: func(ctx context.Context) error {
			if db == nil {
				return gorm.ErrInvalidDB
			}
			var ok int
			return db.WithContext(ctx).Raw("SELECT 1").Row().Scan(&ok)
		},
	}
}

// LivenessCheck reports an in-process component's health via a predicate
// function, such as the hook worker or the Discord Gateway listener.
func LivenessCheck(name string, required bool, probe func() bool) Check {
	return Check{
		Name:     name,
		Required: required,
		Probe: func(context.Context) error {
			if probe == nil || !probe() {
				return errors.New("dependency unavailable")
			}
			return nil
		},
	}
}

// HTTPCheck performs a credential-free, bounded GET against a third-party
// API root. No token, secret or error body is ever returned to the caller.
func HTTPCheck(name string, required bool, endpoint string) Check {
	return Check{
		Name:     name,
		Required: required,
		Probe: func(ctx context.Context) error {
			if endpoint == "" {
				return errors.New("endpoint not configured")
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
			if err != nil {
				return err
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<10))
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return fmt.Errorf("unexpected status %d", resp.StatusCode)
			}
			return nil
		},
	}
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
