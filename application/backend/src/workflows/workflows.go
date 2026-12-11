// Package workflows creates workflows in the database from the React Flow
// graph sent by the editor.
package workflows

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WorkflowNode struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	CatalogID int64  `json:"catalogId"`
}

type WorkflowEdge struct {
	Source       string `json:"source"`
	Target       string `json:"target"`
	SourceHandle string `json:"sourceHandle"`
}

type CreateWorkflowRequest struct {
	Name        string         `json:"name" binding:"required,max=20"`
	Description *string        `json:"description"`
	Nodes       []WorkflowNode `json:"nodes"`
	Edges       []WorkflowEdge `json:"edges"`
}

func nullID(id int64) sql.NullInt64 {
	return sql.NullInt64{Int64: id, Valid: id != 0}
}

func nullDescription(description *string) sql.NullString {
	if description == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *description, Valid: true}
}

// resolveGraph maps the editor graph to the four catalog references used by
// the workflows table. The rules mirror the CHECK constraint in 001_init.sql:
// no condition requires reaction_true with no reaction_false, while a
// condition requires at least one of the two reactions.
func resolveGraph(req CreateWorkflowRequest) (actionID, conditionID, trueID, falseID int64, err error) {
	var action, condition *WorkflowNode
	reactions := make(map[string]WorkflowNode)

	for _, node := range req.Nodes {
		switch node.Type {
		case "action":
			if action != nil {
				return 0, 0, 0, 0, errors.New("A workflow can only have one action")
			}
			current := node
			action = &current
		case "condition":
			if condition != nil {
				return 0, 0, 0, 0, errors.New("A workflow can only have one condition")
			}
			current := node
			condition = &current
		case "reaction":
			reactions[node.ID] = node
		default:
			return 0, 0, 0, 0, fmt.Errorf("Unknown node type %q", node.Type)
		}
	}

	if action == nil {
		return 0, 0, 0, 0, errors.New("A workflow needs one action")
	}
	if action.CatalogID == 0 {
		return 0, 0, 0, 0, errors.New("The action is missing its catalog item")
	}
	if condition != nil && condition.CatalogID == 0 {
		return 0, 0, 0, 0, errors.New("The condition is missing its catalog item")
	}
	for _, reaction := range reactions {
		if reaction.CatalogID == 0 {
			return 0, 0, 0, 0, errors.New("A reaction is missing its catalog item")
		}
	}

	if condition == nil {
		for _, edge := range req.Edges {
			reaction, ok := reactions[edge.Target]
			if !ok || edge.Source != action.ID {
				continue
			}
			if trueID != 0 && trueID != reaction.CatalogID {
				return 0, 0, 0, 0, errors.New("A workflow without a condition can only have one reaction")
			}
			trueID = reaction.CatalogID
		}
		if trueID == 0 {
			return 0, 0, 0, 0, errors.New("A workflow without a condition needs a reaction connected to the action")
		}
		return action.CatalogID, 0, trueID, 0, nil
	}

	connected := false
	for _, edge := range req.Edges {
		if edge.Source == action.ID && edge.Target == condition.ID {
			connected = true
			break
		}
	}
	if !connected {
		return 0, 0, 0, 0, errors.New("The action must be connected to the condition")
	}

	for _, edge := range req.Edges {
		if edge.Source != condition.ID {
			continue
		}
		reaction, ok := reactions[edge.Target]
		if !ok {
			continue
		}
		switch edge.SourceHandle {
		case "out-1":
			if trueID != 0 && trueID != reaction.CatalogID {
				return 0, 0, 0, 0, errors.New("Only one reaction is allowed on the true branch")
			}
			trueID = reaction.CatalogID
		case "out-2":
			if falseID != 0 && falseID != reaction.CatalogID {
				return 0, 0, 0, 0, errors.New("Only one reaction is allowed on the false branch")
			}
			falseID = reaction.CatalogID
		default:
			return 0, 0, 0, 0, errors.New("A condition reaction must be connected to out-1 or out-2")
		}
	}
	if trueID == 0 && falseID == 0 {
		return 0, 0, 0, 0, errors.New("A workflow with a condition needs at least one reaction")
	}

	return action.CatalogID, condition.CatalogID, trueID, falseID, nil
}

// CreateWorkflow godoc
//
//	@Summary		Create a workflow
//	@Description	Save a workflow graph, validating it against the database schema rules.
//	@Tags			workflows
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			workflow	body		CreateWorkflowRequest	true	"Workflow graph"
//	@Success		201		{object}	map[string]interface{}
//	@Failure		400		{object}	map[string]string
//	@Failure		401		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/workflows [post]
func CreateWorkflow(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateWorkflowRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// The owner is never read from the request body: it is the subject of
		// the JWT validated by JwtGuard, i.e. the user creating the workflow.
		ownerRaw, ok := c.Get("user_id")
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		ownerID, err := strconv.ParseInt(fmt.Sprint(ownerRaw), 10, 64)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id"})
			return
		}

		var activeOwners int64
		if err := db.Table("users").
			Where("id = ? AND active = ?", ownerID, true).
			Count(&activeOwners).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if activeOwners == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found or disabled"})
			return
		}

		actionID, conditionID, trueID, falseID, err := resolveGraph(req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var id int64
		err = db.Raw(`INSERT INTO workflows
			(owner_id, name, description, action_id, condition_id, reaction_true_id, reaction_false_id)
			VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`,
			ownerID, req.Name, nullDescription(req.Description),
			nullID(actionID), nullID(conditionID), nullID(trueID), nullID(falseID),
		).Row().Scan(&id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"id": id, "name": req.Name})
	}
}
