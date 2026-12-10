package seed

import (
	"strings"
	"testing"
)

func TestStatements(t *testing.T) {
	if len(statements) != 4 {
		t.Fatalf("expected 4 seed statements, got %d", len(statements))
	}
	for i, statement := range statements {
		if !strings.Contains(strings.ToUpper(statement), "INSERT INTO") {
			t.Errorf("statement %d is not an INSERT: %s", i+1, statement)
		}
		if !strings.Contains(strings.ToUpper(statement), "ON CONFLICT") {
			t.Errorf("statement %d is not idempotent: %s", i+1, statement)
		}
	}
}
