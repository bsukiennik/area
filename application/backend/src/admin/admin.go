// Package admin implements the ENG-ADMIN administration area. All responses
// are built from explicit safe projections: password hashes, OAuth access
// tokens and webhook tokens never leave this package.
package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AuditRecord is an append-only record of a state-changing administrative
// action, with the actor and the time at which it happened.
type AuditRecord struct {
	ID          uint      `json:"id" gorm:"column:id;primaryKey"`
	ActorUserID uint      `json:"actor_user_id" gorm:"column:actor_user_id"`
	ActorEmail  string    `json:"actor_email" gorm:"column:actor_email"`
	Action      string    `json:"action" gorm:"column:action"`
	TargetType  string    `json:"target_type" gorm:"column:target_type"`
	TargetID    uint      `json:"target_id" gorm:"column:target_id"`
	Details     *string   `json:"details" gorm:"column:details"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at"`
}

func (AuditRecord) TableName() string { return "admin_audit_log" }

// AuditInput describes an administrative mutation to record.
type AuditInput struct {
	Action     string
	TargetType string
	TargetID   uint
	Details    *string
}

// RecordAudit inserts an audit entry inside tx so the audit record and the
// state change commit or roll back together.
func RecordAudit(ctx context.Context, tx *gorm.DB, actorID uint, actorEmail string, input AuditInput) (*AuditRecord, error) {
	record := &AuditRecord{
		ActorUserID: actorID,
		ActorEmail:  actorEmail,
		Action:      input.Action,
		TargetType:  input.TargetType,
		TargetID:    input.TargetID,
		Details:     input.Details,
		CreatedAt:   time.Now().UTC(),
	}
	if err := tx.WithContext(ctx).Create(record).Error; err != nil {
		return nil, err
	}
	return record, nil
}

// Safe projections returned by the administration API.

type UserSummary struct {
	ID          uint      `json:"id"`
	Email       string    `json:"email"`
	Role        string    `json:"role"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	Connections int64     `json:"connections"`
	Workflows   int64     `json:"workflows"`
}

type UserDetail struct {
	UserSummary
	ConnectionNames []string `json:"connection_names"`
}

type ServiceSummary struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	Connections int64     `json:"connections"`
	Workflows   int64     `json:"workflows"`
}

type AreaSummary struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Description   *string   `json:"description"`
	Trigger       string    `json:"trigger"`
	Condition     *string   `json:"condition"`
	Reaction      *string   `json:"reaction"`
	ReactionFalse *string   `json:"reaction_false"`
	CreatedAt     time.Time `json:"created_at"`
	// ExecutionsURL links to SYS-OBS execution records for this AREA when that
	// feature is enabled. ENG-ADMIN never stores or duplicates run data.
	ExecutionsURL *string `json:"executions_url,omitempty"`
}

type AdminOverview struct {
	Users          int64         `json:"users"`
	ActiveUsers    int64         `json:"active_users"`
	Services       int64         `json:"services"`
	ActiveServices int64         `json:"active_services"`
	Audit          []AuditRecord `json:"recent_audit"`
}

type updateRequest struct {
	Active *bool   `json:"active"`
	Role   *string `json:"role"`
}

// executionsBase is the documented link contract to SYS-OBS execution records.
// Set ADMIN_EXECUTIONS_URL to the observability view base URL (for example
// "/executions?area="). When unset, no link is emitted.
func executionsBase() string {
	return os.Getenv("ADMIN_EXECUTIONS_URL")
}

func actorFromContext(c *gin.Context) (uint, string, error) {
	idRaw, ok := c.Get("user_id")
	if !ok {
		return 0, "", errors.New("authentication required")
	}
	id, err := strconv.ParseUint(fmt.Sprint(idRaw), 10, 64)
	if err != nil || id == 0 {
		return 0, "", errors.New("invalid actor id")
	}
	return uint(id), c.GetString("email"), nil
}

func parsePathID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid id")
	}
	return uint(id), nil
}

func badRequest(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
}
