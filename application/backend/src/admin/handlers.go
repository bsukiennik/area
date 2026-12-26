package admin

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	text := value.String
	return &text
}

type userRow struct {
	ID          uint           `gorm:"column:id"`
	Email       string         `gorm:"column:email"`
	Role        string         `gorm:"column:role"`
	Active      bool           `gorm:"column:active"`
	CreatedAt   time.Time      `gorm:"column:created_at"`
	Connections int64          `gorm:"column:connections"`
	Workflows   int64          `gorm:"column:workflows"`
	Names       sql.NullString `gorm:"column:connection_names"`
}

func toUserSummary(row userRow) UserSummary {
	return UserSummary{
		ID:          row.ID,
		Email:       row.Email,
		Role:        row.Role,
		Active:      row.Active,
		CreatedAt:   row.CreatedAt,
		Connections: row.Connections,
		Workflows:   row.Workflows,
	}
}

func toUserDetail(row userRow) UserDetail {
	detail := UserDetail{UserSummary: toUserSummary(row)}
	if row.Names.Valid && row.Names.String != "" {
		detail.ConnectionNames = strings.Split(row.Names.String, ",")
	} else {
		detail.ConnectionNames = []string{}
	}
	return detail
}

func userSelect(db *gorm.DB) string {
	aggregate := "STRING_AGG(s.name, ',')"
	if strings.Contains(strings.ToLower(db.Dialector.Name()), "sqlite") {
		aggregate = "GROUP_CONCAT(s.name, ',')"
	}
	return fmt.Sprintf(`u.id, u.email, u.role, u.active, u.created_at,
		(SELECT COUNT(*) FROM service_connections sc WHERE sc.user_id = u.id) AS connections,
		(SELECT COUNT(*) FROM workflows w WHERE w.owner_id = u.id) AS workflows,
		(SELECT %s FROM service_connections sc
			JOIN services s ON s.id = sc.service_id WHERE sc.user_id = u.id) AS connection_names`, aggregate)
}

// Overview godoc
//
//	@Summary		Administration overview
//	@Description	Return counts and the most recent audit entries for the administration area.
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	AdminOverview
//	@Failure		401	{object}	map[string]string
//	@Failure		403	{object}	map[string]string
//	@Router			/admin [get]
func Overview(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		overview := AdminOverview{Audit: make([]AuditRecord, 0)}
		if err := db.Table("users").Where("active = ?", true).Count(&overview.ActiveUsers).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load users"})
			return
		}
		if err := db.Table("users").Count(&overview.Users).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load users"})
			return
		}
		if err := db.Table("services").Where("active = ?", true).Count(&overview.ActiveServices).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load services"})
			return
		}
		if err := db.Table("services").Count(&overview.Services).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load services"})
			return
		}
		if err := db.Order("id DESC").Limit(20).Find(&overview.Audit).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load audit log"})
			return
		}
		c.JSON(http.StatusOK, overview)
	}
}

// ListUsers godoc
//
//	@Summary		List users (admin)
//	@Description	Inspect accounts without password hashes or third-party tokens.
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		UserSummary
//	@Failure		403	{object}	map[string]string
//	@Router			/admin/users [get]
func ListUsers(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows := make([]userRow, 0)
		err := db.Table("users AS u").
			Select(userSelect(db)).
			Order("u.id ASC").Scan(&rows).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load users"})
			return
		}
		users := make([]UserSummary, 0, len(rows))
		for _, row := range rows {
			users = append(users, toUserSummary(row))
		}
		c.JSON(http.StatusOK, users)
	}
}

// GetUser godoc
//
//	@Summary		Inspect a user (admin)
//	@Description	Return account details and connected service names, never credentials or tokens.
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"User ID"
//	@Success		200	{object}	UserDetail
//	@Failure		403	{object}	map[string]string
//	@Failure		404	{object}	map[string]string
//	@Router			/admin/users/{id} [get]
func GetUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parsePathID(c)
		if err != nil {
			badRequest(c, err)
			return
		}
		var row userRow
		err = db.Table("users AS u").Select(userSelect(db)).Where("u.id = ?", id).Scan(&row).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load user"})
			return
		}
		if row.ID == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusOK, toUserDetail(row))
	}
}

// UpdateUser godoc
//
//	@Summary		Enable, disable or change the role of a user (admin)
//	@Description	State change is recorded in the audit log with actor and time. Administrators cannot disable or demote themselves.
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int				true	"User ID"
//	@Param			update	body		updateRequest	true	"Active flag and/or role"
//	@Success		200		{object}	UserDetail
//	@Failure		400		{object}	map[string]string
//	@Failure		403		{object}	map[string]string
//	@Failure		404		{object}	map[string]string
//	@Router			/admin/users/{id} [patch]
func UpdateUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parsePathID(c)
		if err != nil {
			badRequest(c, err)
			return
		}
		var input updateRequest
		if err := c.ShouldBindJSON(&input); err != nil || (input.Active == nil && input.Role == nil) {
			badRequest(c, errors.New("provide active and/or role"))
			return
		}
		if input.Role != nil && *input.Role != "user" && *input.Role != "admin" {
			badRequest(c, errors.New("role must be user or admin"))
			return
		}
		actorID, actorEmail, err := actorFromContext(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if actorID == id && ((input.Active != nil && !*input.Active) || (input.Role != nil && *input.Role != "admin")) {
			c.JSON(http.StatusForbidden, gin.H{"error": "cannot disable or demote yourself"})
			return
		}

		var details []string
		err = db.Transaction(func(tx *gorm.DB) error {
			updates := map[string]any{}
			var current struct {
				Email  string
				Active bool
				Role   string
			}
			if err := tx.Table("users").Select("email, active, role").Where("id = ?", id).First(&current).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return gorm.ErrRecordNotFound
				}
				return err
			}
			if input.Active != nil && *input.Active != current.Active {
				updates["active"] = *input.Active
				details = append(details, fmt.Sprintf("active: %t -> %t", current.Active, *input.Active))
			}
			if input.Role != nil && *input.Role != current.Role {
				updates["role"] = *input.Role
				details = append(details, fmt.Sprintf("role: %s -> %s", current.Role, *input.Role))
			}
			if len(updates) == 0 {
				return nil
			}
			if err := tx.Table("users").Where("id = ?", id).Updates(updates).Error; err != nil {
				return err
			}
			detail := strings.Join(details, "; ")
			_, err := RecordAudit(c.Request.Context(), tx, actorID, actorEmail, AuditInput{
				Action:     "user.update",
				TargetType: "user",
				TargetID:   id,
				Details:    &detail,
			})
			return err
		})
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update user"})
			return
		}
		GetUser(db)(c)
	}
}

// ListServices godoc
//
//	@Summary		List services (admin)
//	@Description	Inspect services and their active state.
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		ServiceSummary
//	@Failure		403	{object}	map[string]string
//	@Router			/admin/services [get]
func ListServices(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows := make([]ServiceSummary, 0)
		err := db.Table("services AS s").
			Select(`s.id, s.name, s.active, s.created_at,
				(SELECT COUNT(*) FROM service_connections sc WHERE sc.service_id = s.id) AS connections,
				(SELECT COUNT(*) FROM workflows w WHERE w.action_id IN
					(SELECT id FROM actions WHERE service_id = s.id)) AS workflows`).
			Order("s.id ASC").Scan(&rows).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load services"})
			return
		}
		c.JSON(http.StatusOK, rows)
	}
}

// GetService godoc
//
//	@Summary		Inspect a service (admin)
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"Service ID"
//	@Success		200	{object}	ServiceSummary
//	@Failure		403	{object}	map[string]string
//	@Failure		404	{object}	map[string]string
//	@Router			/admin/services/{id} [get]
func GetService(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parsePathID(c)
		if err != nil {
			badRequest(c, err)
			return
		}
		var row ServiceSummary
		err = db.Table("services AS s").
			Select(`s.id, s.name, s.active, s.created_at,
				(SELECT COUNT(*) FROM service_connections sc WHERE sc.service_id = s.id) AS connections,
				(SELECT COUNT(*) FROM workflows w WHERE w.action_id IN
					(SELECT id FROM actions WHERE service_id = s.id)) AS workflows`).
			Where("s.id = ?", id).Scan(&row).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load service"})
			return
		}
		if row.ID == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
			return
		}
		c.JSON(http.StatusOK, row)
	}
}

// UpdateService godoc
//
//	@Summary		Enable or disable a service (admin)
//	@Description	Disabling a service stops deliveries and reactions that depend on it. State change is audited with actor and time.
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int				true	"Service ID"
//	@Param			update	body		updateRequest	true	"Active flag"
//	@Success		200		{object}	ServiceSummary
//	@Failure		400		{object}	map[string]string
//	@Failure		403		{object}	map[string]string
//	@Failure		404		{object}	map[string]string
//	@Router			/admin/services/{id} [patch]
func UpdateService(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parsePathID(c)
		if err != nil {
			badRequest(c, err)
			return
		}
		var input updateRequest
		if err := c.ShouldBindJSON(&input); err != nil || input.Active == nil {
			badRequest(c, errors.New("provide active"))
			return
		}
		actorID, actorEmail, err := actorFromContext(c)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var current struct {
				Name   string
				Active bool
			}
			if err := tx.Table("services").Select("name, active").Where("id = ?", id).First(&current).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return gorm.ErrRecordNotFound
				}
				return err
			}
			if *input.Active == current.Active {
				return nil
			}
			if err := tx.Table("services").Where("id = ?", id).Update("active", *input.Active).Error; err != nil {
				return err
			}
			detail := fmt.Sprintf("%s: active %t -> %t", current.Name, current.Active, *input.Active)
			_, err := RecordAudit(c.Request.Context(), tx, actorID, actorEmail, AuditInput{
				Action:     "service.update",
				TargetType: "service",
				TargetID:   id,
				Details:    &detail,
			})
			return err
		})
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "service not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update service"})
			return
		}
		GetService(db)(c)
	}
}

// ListUserAreas godoc
//
//	@Summary		Inspect a user's AREA workflows (admin)
//	@Description	Return workflow definitions without third-party tokens or webhook secrets, with a link to execution records when SYS-OBS is enabled.
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"User ID"
//	@Success		200	{array}		AreaSummary
//	@Failure		403	{object}	map[string]string
//	@Failure		404	{object}	map[string]string
//	@Router			/admin/users/{id}/areas [get]
func ListUserAreas(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parsePathID(c)
		if err != nil {
			badRequest(c, err)
			return
		}
		var userExists int64
		if err := db.Table("users").Where("id = ?", id).Count(&userExists).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not look up user"})
			return
		}
		if userExists == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}

		type areaRow struct {
			ID            int64          `gorm:"column:id"`
			Name          string         `gorm:"column:name"`
			Description   sql.NullString `gorm:"column:description"`
			Trigger       sql.NullString `gorm:"column:trigger"`
			Condition     sql.NullString `gorm:"column:condition"`
			Reaction      sql.NullString `gorm:"column:reaction"`
			ReactionFalse sql.NullString `gorm:"column:reaction_false"`
			CreatedAt     time.Time      `gorm:"column:created_at"`
		}
		rows := make([]areaRow, 0)
		err = db.Table("workflows AS w").
			Select(`w.id, w.name, w.description, w.created_at,
				a.name AS trigger, c.name AS condition,
				rt.name AS reaction, rf.name AS reaction_false`).
			Joins("JOIN actions AS a ON a.id = w.action_id").
			Joins("LEFT JOIN conditions AS c ON c.id = w.condition_id").
			Joins("LEFT JOIN reactions AS rt ON rt.id = w.reaction_true_id").
			Joins("LEFT JOIN reactions AS rf ON rf.id = w.reaction_false_id").
			Where("w.owner_id = ?", id).
			Order("w.id DESC").Scan(&rows).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load user AREA"})
			return
		}

		base := executionsBase()
		areas := make([]AreaSummary, 0, len(rows))
		for _, row := range rows {
			area := AreaSummary{
				ID:            row.ID,
				Name:          row.Name,
				Description:   nullableString(row.Description),
				Trigger:       nullableName(row.Trigger),
				Condition:     nullableString(row.Condition),
				Reaction:      nullableString(row.Reaction),
				ReactionFalse: nullableString(row.ReactionFalse),
				CreatedAt:     row.CreatedAt,
			}
			if base != "" {
				url := fmt.Sprintf("%s%d", base, row.ID)
				area.ExecutionsURL = &url
			}
			areas = append(areas, area)
		}
		c.JSON(http.StatusOK, areas)
	}
}

func nullableName(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

// ListAudit godoc
//
//	@Summary		List administrative audit records
//	@Description	Return state-changing administrative actions with actor and timestamp.
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{array}		AuditRecord
//	@Failure		403	{object}	map[string]string
//	@Router			/admin/audit [get]
func ListAudit(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		records := make([]AuditRecord, 0)
		if err := db.Order("id DESC").Limit(200).Find(&records).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load audit log"})
			return
		}
		c.JSON(http.StatusOK, records)
	}
}
