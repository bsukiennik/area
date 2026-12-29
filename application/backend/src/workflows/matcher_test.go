package workflows

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"main.go/contracts"
)

func newMatcherDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "matcher.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	for _, statement := range []string{
		`CREATE TABLE services (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE)`,
		`CREATE TABLE actions (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, service_id INTEGER NOT NULL)`,
		`CREATE TABLE conditions (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, service_id INTEGER NOT NULL)`,
		`CREATE TABLE reactions (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, service_id INTEGER NOT NULL)`,
		`CREATE TABLE workflows (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			owner_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			action_id INTEGER NOT NULL,
			condition_id INTEGER,
			condition_keyword VARCHAR(255),
			reaction_true_id INTEGER,
			reaction_false_id INTEGER
		)`,
		`INSERT INTO services (id, name) VALUES (1, 'GitHub'), (2, 'GitLab')`,
		`INSERT INTO actions (id, name, service_id) VALUES (1, 'On pull request', 1), (2, 'On pull request', 2)`,
		`INSERT INTO conditions (id, name, service_id) VALUES (1, 'Branch is main', 1), (2, 'Always', 1)`,
		`INSERT INTO reactions (id, name, service_id) VALUES (1, 'Add comment', 1), (2, 'Close pull request', 1)`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("setup statement %q: %v", statement, err)
		}
	}
	return db
}

func addWorkflow(t *testing.T, db *gorm.DB, id, ownerID, actionID int64, conditionID, trueID, falseID any) {
	t.Helper()
	err := db.Exec(`INSERT INTO workflows
		(id, owner_id, name, action_id, condition_id, reaction_true_id, reaction_false_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		id, ownerID, fmt.Sprintf("workflow-%d", id), actionID, conditionID, trueID, falseID,
	).Error
	if err != nil {
		t.Fatalf("insert workflow: %v", err)
	}
}

func prEvent(base string) contracts.Event {
	return contracts.Event{
		Service:      "GitHub",
		Type:         "pull_request",
		ResourceID:   "123",
		ResourceName: "alice/repo",
		Attributes: map[string]any{
			contracts.AttrPullRequestNumber: 42,
			contracts.AttrBaseRef:           base,
		},
	}
}

func TestMatchForEvent(t *testing.T) {
	t.Run("selects the true reaction on main", func(t *testing.T) {
		db := newMatcherDB(t)
		addWorkflow(t, db, 10, 7, 1, 1, 1, nil)

		matches, err := MatchForEvent(context.Background(), db, "GitHub", 7, prEvent("main"))
		if err != nil {
			t.Fatalf("MatchForEvent: %v", err)
		}
		if len(matches) != 1 || matches[0].WorkflowID != 10 || matches[0].ReactionName != "Add comment" {
			t.Fatalf("unexpected matches: %+v", matches)
		}
	})

	t.Run("selects the false reaction on another branch", func(t *testing.T) {
		db := newMatcherDB(t)
		addWorkflow(t, db, 10, 7, 1, 1, 1, 2)

		matches, err := MatchForEvent(context.Background(), db, "GitHub", 7, prEvent("feature"))
		if err != nil {
			t.Fatalf("MatchForEvent: %v", err)
		}
		if len(matches) != 1 || matches[0].ReactionName != "Close pull request" {
			t.Fatalf("unexpected matches: %+v", matches)
		}
	})

	t.Run("workflow without a condition takes the true branch", func(t *testing.T) {
		db := newMatcherDB(t)
		addWorkflow(t, db, 10, 7, 1, nil, 1, nil)

		matches, err := MatchForEvent(context.Background(), db, "GitHub", 7, prEvent("feature"))
		if err != nil || len(matches) != 1 || matches[0].ReactionName != "Add comment" {
			t.Fatalf("unexpected matches: %+v, %v", matches, err)
		}
	})

	t.Run("push matches nothing", func(t *testing.T) {
		db := newMatcherDB(t)
		addWorkflow(t, db, 10, 7, 1, 1, 1, nil)

		event := prEvent("main")
		event.Type = "push"
		matches, err := MatchForEvent(context.Background(), db, "GitHub", 7, event)
		if err != nil || len(matches) != 0 {
			t.Fatalf("unexpected matches: %+v, %v", matches, err)
		}
	})

	t.Run("workflows of another owner are ignored", func(t *testing.T) {
		db := newMatcherDB(t)
		addWorkflow(t, db, 10, 7, 1, 1, 1, nil)

		matches, err := MatchForEvent(context.Background(), db, "GitHub", 8, prEvent("main"))
		if err != nil || len(matches) != 0 {
			t.Fatalf("unexpected matches: %+v, %v", matches, err)
		}
	})

	t.Run("unknown conditions are skipped", func(t *testing.T) {
		db := newMatcherDB(t)
		addWorkflow(t, db, 10, 7, 1, 2, 1, nil)

		matches, err := MatchForEvent(context.Background(), db, "GitHub", 7, prEvent("main"))
		if err != nil || len(matches) != 0 {
			t.Fatalf("unexpected matches: %+v, %v", matches, err)
		}
	})

	t.Run("another service's action is ignored", func(t *testing.T) {
		db := newMatcherDB(t)
		addWorkflow(t, db, 10, 7, 2, 1, 1, nil)

		matches, err := MatchForEvent(context.Background(), db, "GitHub", 7, prEvent("main"))
		if err != nil || len(matches) != 0 {
			t.Fatalf("unexpected matches: %+v, %v", matches, err)
		}
	})
}

func TestMatchForEventError(t *testing.T) {
	db := newMatcherDB(t)
	if err := db.Exec(`DROP TABLE workflows`).Error; err != nil {
		t.Fatalf("drop workflows: %v", err)
	}
	if _, err := MatchForEvent(context.Background(), db, "GitHub", 7, prEvent("main")); err == nil {
		t.Fatal("expected a lookup error")
	}
}

func TestMatchForDiscordMessage(t *testing.T) {
	db := newMatcherDB(t)
	for _, statement := range []string{
		`INSERT INTO services (id, name) VALUES (3, 'Discord')`,
		`INSERT INTO actions (id, name, service_id) VALUES (3, 'On message', 3)`,
		`INSERT INTO reactions (id, name, service_id) VALUES (3, 'Send Discord message', 3)`,
		`INSERT INTO workflows
			(id, owner_id, name, action_id, reaction_true_id)
			VALUES (20, 7, 'discord workflow', 3, 3)`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("seed Discord catalog: %v", err)
		}
	}

	event := contracts.Event{
		Service:      "Discord",
		Type:         "message_create",
		ResourceID:   "123",
		ResourceName: "general",
		Attributes: map[string]any{
			contracts.AttrAuthorID:       "u1",
			contracts.AttrMessageContent: "hello",
		},
	}
	matches, err := MatchForEvent(context.Background(), db, "Discord", 7, event)
	if err != nil {
		t.Fatalf("MatchForEvent: %v", err)
	}
	if len(matches) != 1 || matches[0].WorkflowID != 20 || matches[0].ReactionName != SendMessageNameForTest {
		t.Fatalf("unexpected matches: %+v", matches)
	}

	// A Discord event must not accidentally match a GitHub workflow.
	matches, err = MatchForEvent(context.Background(), db, "GitHub", 7, event)
	if err != nil || len(matches) != 0 {
		t.Fatalf("GitHub matched a Discord event: %+v, %v", matches, err)
	}
}

const SendMessageNameForTest = "Send Discord message"

func TestMatchForMessageContainsKeyword(t *testing.T) {
	db := newMatcherDB(t)
	for _, statement := range []string{
		`INSERT INTO services (id, name) VALUES (3, 'Discord')`,
		`INSERT INTO actions (id, name, service_id) VALUES (3, 'On message', 3)`,
		`INSERT INTO conditions (id, name, service_id) VALUES (3, 'Contains keyword', 3)`,
		`INSERT INTO reactions (id, name, service_id) VALUES (3, 'Send Discord message', 3), (4, 'Close pull request', 1)`,
		`INSERT INTO workflows (id, owner_id, name, action_id, condition_id, condition_keyword, reaction_true_id, reaction_false_id)
			VALUES (30, 7, 'keyword', 3, 3, 'DEPLOY', 3, 4)`,
		`INSERT INTO workflows (id, owner_id, name, action_id, condition_id, reaction_true_id)
			VALUES (31, 7, 'missing keyword', 3, 3, 3)`,
	} {
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("seed keyword catalog: %v", err)
		}
	}

	event := func(content string) contracts.Event {
		return contracts.Event{
			Service: "Discord", Type: "message_create", ResourceID: "123",
			Attributes: map[string]any{contracts.AttrMessageContent: content},
		}
	}

	matches, err := MatchForEvent(context.Background(), db, "Discord", 7, event("please deploy-bot now"))
	if err != nil || len(matches) != 1 || matches[0].WorkflowID != 30 || matches[0].ReactionName != "Send Discord message" {
		t.Fatalf("matching message got %+v, %v", matches, err)
	}

	matches, err = MatchForEvent(context.Background(), db, "Discord", 7, event("hello world"))
	if err != nil || len(matches) != 1 || matches[0].WorkflowID != 30 || matches[0].ReactionName != "Close pull request" {
		t.Fatalf("non-matching message got %+v, %v", matches, err)
	}

	// Workflow 30 takes its false branch; workflow 31 has no keyword and no
	// false reaction, so its true branch must never fire.
	matches, err = MatchForEvent(context.Background(), db, "Discord", 7, event("nothing here"))
	if err != nil || len(matches) != 1 || matches[0].WorkflowID != 30 || matches[0].ReactionName != "Close pull request" {
		t.Fatalf("missing keyword workflows got %+v, %v", matches, err)
	}
}
