package workflows

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newWorkflowsDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "workflows.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	for _, statement := range []string{
		`CREATE TABLE workflows (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			owner_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT,
			action_id INTEGER NOT NULL,
			condition_id INTEGER,
			condition_keyword VARCHAR(255),
			reaction_true_id INTEGER,
			reaction_false_id INTEGER
		)`,
		`CREATE TABLE actions (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`,
		`CREATE TABLE conditions (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`,
		`CREATE TABLE reactions (id INTEGER PRIMARY KEY, name TEXT NOT NULL)`,
		`INSERT INTO actions (id, name) VALUES (1, 'On pull request')`,
		`INSERT INTO conditions (id, name) VALUES (1, 'Branch is main')`,
		`INSERT INTO reactions (id, name) VALUES (1, 'Add comment'), (2, 'Close pull request')`,
		`INSERT INTO workflows
			(owner_id, name, action_id, condition_id, reaction_true_id, reaction_false_id)
			VALUES (1, 'mine', 1, 1, 1, 2)`,
		`INSERT INTO workflows (owner_id, name, action_id, reaction_true_id)
			VALUES (2, 'someone else', 1, 1)`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("seed workflow: %v", err)
		}
	}
	return db
}

func TestGetWorkflowsOnlyReturnsOwnedWorkflows(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", "1")
		c.Next()
	})
	router.GET("/workflows", GetWorkflows(newWorkflowsDB(t)))

	req := httptest.NewRequest(http.MethodGet, "/workflows", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var workflows []Workflow
	if err := json.Unmarshal(rec.Body.Bytes(), &workflows); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(workflows) != 1 {
		t.Fatalf("returned %d workflows, want 1: %+v", len(workflows), workflows)
	}
	workflow := workflows[0]
	if workflow.ID != 1 || workflow.Name != "mine" {
		t.Fatalf("unexpected workflow: %+v", workflow)
	}
	if workflow.Trigger != "On pull request" {
		t.Errorf("trigger = %q", workflow.Trigger)
	}
	if workflow.Condition == nil || *workflow.Condition != "Branch is main" {
		t.Errorf("condition = %v", workflow.Condition)
	}
	if workflow.Reaction == nil || *workflow.Reaction != "Add comment" {
		t.Errorf("reaction = %v", workflow.Reaction)
	}
	if workflow.ReactionFalse == nil || *workflow.ReactionFalse != "Close pull request" {
		t.Errorf("reaction_false = %v", workflow.ReactionFalse)
	}
}

func TestGetWorkflowsRequiresUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/workflows", GetWorkflows(newWorkflowsDB(t)))

	req := httptest.NewRequest(http.MethodGet, "/workflows", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}
