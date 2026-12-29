package workflows

import (
	"strings"
	"testing"
)

func TestResolveGraph(t *testing.T) {
	action := WorkflowNode{ID: "a", Type: "action", CatalogID: 1}
	condition := WorkflowNode{ID: "c", Type: "condition", CatalogID: 2}
	trueReaction := WorkflowNode{ID: "t", Type: "reaction", CatalogID: 3}
	falseReaction := WorkflowNode{ID: "f", Type: "reaction", CatalogID: 4}

	tests := []struct {
		name      string
		nodes     []WorkflowNode
		edges     []WorkflowEdge
		wantTrue  int64
		wantFalse int64
		wantErr   string
	}{
		{
			name:     "no condition with one reaction",
			nodes:    []WorkflowNode{action, trueReaction},
			edges:    []WorkflowEdge{{Source: "a", Target: "t", SourceHandle: "out"}},
			wantTrue: 3,
		},
		{
			name:  "condition with both branches",
			nodes: []WorkflowNode{action, condition, trueReaction, falseReaction},
			edges: []WorkflowEdge{
				{Source: "a", Target: "c", SourceHandle: "out"},
				{Source: "c", Target: "t", SourceHandle: "out-1"},
				{Source: "c", Target: "f", SourceHandle: "out-2"},
			},
			wantTrue:  3,
			wantFalse: 4,
		},
		{
			name:  "condition with false branch only",
			nodes: []WorkflowNode{action, condition, falseReaction},
			edges: []WorkflowEdge{
				{Source: "a", Target: "c"},
				{Source: "c", Target: "f", SourceHandle: "out-2"},
			},
			wantFalse: 4,
		},
		{
			name:    "missing action",
			nodes:   []WorkflowNode{trueReaction},
			edges:   []WorkflowEdge{{Source: "a", Target: "t"}},
			wantErr: "needs one action",
		},
		{
			name:    "two actions",
			nodes:   []WorkflowNode{action, action, trueReaction},
			edges:   []WorkflowEdge{{Source: "a", Target: "t"}},
			wantErr: "can only have one action",
		},
		{
			name:    "no condition and no reaction",
			nodes:   []WorkflowNode{action},
			wantErr: "needs a reaction connected to the action",
		},
		{
			name:    "condition not connected",
			nodes:   []WorkflowNode{action, condition, trueReaction},
			edges:   []WorkflowEdge{{Source: "c", Target: "t", SourceHandle: "out-1"}},
			wantErr: "must be connected to the condition",
		},
		{
			name:    "condition without reaction",
			nodes:   []WorkflowNode{action, condition},
			edges:   []WorkflowEdge{{Source: "a", Target: "c"}},
			wantErr: "needs at least one reaction",
		},
		{
			name:  "unknown condition handle",
			nodes: []WorkflowNode{action, condition, trueReaction},
			edges: []WorkflowEdge{
				{Source: "a", Target: "c"},
				{Source: "c", Target: "t", SourceHandle: "out"},
			},
			wantErr: "out-1 or out-2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, trueID, falseID, _, err := resolveGraph(CreateWorkflowRequest{Nodes: tt.nodes, Edges: tt.edges})
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if trueID != tt.wantTrue || falseID != tt.wantFalse {
				t.Errorf("got true=%d false=%d, want true=%d false=%d", trueID, falseID, tt.wantTrue, tt.wantFalse)
			}
		})
	}
}

func TestResolveGraphConditionKeyword(t *testing.T) {
	action := WorkflowNode{ID: "a", Type: "action", CatalogID: 1}
	keyword := "DEPLOY"
	condition := WorkflowNode{ID: "c", Type: "condition", CatalogID: 2, Keyword: &keyword}
	trueReaction := WorkflowNode{ID: "t", Type: "reaction", CatalogID: 3}
	edges := []WorkflowEdge{
		{Source: "a", Target: "c"},
		{Source: "c", Target: "t", SourceHandle: "out-1"},
	}

	_, _, _, _, got, err := resolveGraph(CreateWorkflowRequest{
		Nodes: []WorkflowNode{action, condition, trueReaction}, Edges: edges,
	})
	if err != nil || got == nil || *got != "DEPLOY" {
		t.Fatalf("keyword = %v, err = %v", got, err)
	}

	long := strings.Repeat("x", 256)
	tooLong := condition
	tooLong.Keyword = &long
	_, _, _, _, _, err = resolveGraph(CreateWorkflowRequest{
		Nodes: []WorkflowNode{action, tooLong, trueReaction}, Edges: edges,
	})
	if err == nil || !strings.Contains(err.Error(), "255 characters") {
		t.Fatalf("expected keyword length error, got %v", err)
	}
}
