package workflows

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"main.go/contracts"
)

const (
	githubServiceName             = "GitHub"
	discordServiceName            = "Discord"
	pullRequestTrigger            = "On pull request"
	messageTrigger                = "On message"
	messageEventType              = "message_create"
	mainBranchCondition           = "Branch is main"
	mainBranch                    = "main"
	messageContainsKeywordTrigger = "Contains keyword"
)

// TriggerEvent is the part of a verified GitHub delivery the workflows module
// needs. It deliberately has no dependency on the webhooks delivery layer.
type TriggerEvent struct {
	Type              string
	RepositoryID      int64
	RepositoryName    string
	PullRequestNumber int
	BaseRef           string
	MessageContent    string
}

type catalogRow struct {
	WorkflowID        int64          `gorm:"column:workflow_id"`
	ConditionName     sql.NullString `gorm:"column:condition_name"`
	ConditionKeyword  sql.NullString `gorm:"column:condition_keyword"`
	TrueReactionName  sql.NullString `gorm:"column:true_reaction_name"`
	FalseReactionName sql.NullString `gorm:"column:false_reaction_name"`
}

// MatchForEvent returns the reactions selected by workflows owned by ownerID
// whose trigger matches the event. Workflows with an unknown condition are
// skipped; an empty reaction name means there is nothing to dispatch.
func MatchForEvent(ctx context.Context, db *gorm.DB, service string, ownerID int64, event contracts.Event) ([]contracts.Match, error) {
	matches := make([]contracts.Match, 0)
	action, ok := triggerAction(service, event.Type)
	if !ok {
		return matches, nil
	}
	trigger := triggerFromEvent(event)

	rows := make([]catalogRow, 0)
	query := db.WithContext(ctx).
		Table("workflows AS w").
		Select(`w.id AS workflow_id,
			c.name AS condition_name,
			w.condition_keyword AS condition_keyword,
			rt.name AS true_reaction_name,
			rf.name AS false_reaction_name`).
		Joins("JOIN actions AS a ON a.id = w.action_id").
		Joins("JOIN services AS s ON s.id = a.service_id").
		Joins("LEFT JOIN conditions AS c ON c.id = w.condition_id").
		Joins("LEFT JOIN reactions AS rt ON rt.id = w.reaction_true_id").
		Joins("LEFT JOIN reactions AS rf ON rf.id = w.reaction_false_id").
		Where("w.owner_id = ?", ownerID).
		Where("s.name = ? AND a.name = ?", service, action).
		Scan(&rows)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			return matches, nil
		}
		return nil, fmt.Errorf("workflow lookup failed: %w", query.Error)
	}

	for _, row := range rows {
		reaction := selectReaction(row, trigger)
		if reaction == "" {
			continue
		}
		matches = append(matches, contracts.Match{WorkflowID: row.WorkflowID, ReactionName: reaction})
	}
	return matches, nil
}

// triggerAction maps a service and event type to a catalog action. New
// services are added here, not in the webhooks core.
func triggerAction(service, eventType string) (string, bool) {
	if service == githubServiceName && eventType == "pull_request" {
		return pullRequestTrigger, true
	}
	// Discord messages arrive from the Gateway listener, never from an HTTP
	// webhook, but the core still hands them to this matcher as a normal event.
	if service == discordServiceName && eventType == messageEventType {
		return messageTrigger, true
	}
	return "", false
}

func triggerFromEvent(event contracts.Event) TriggerEvent {
	number, _ := event.Attributes[contracts.AttrPullRequestNumber].(int)
	baseRef, _ := event.Attributes[contracts.AttrBaseRef].(string)
	content, _ := event.Attributes[contracts.AttrMessageContent].(string)
	resourceID, _ := strconv.ParseInt(event.ResourceID, 10, 64)
	return TriggerEvent{
		Type:              event.Type,
		RepositoryID:      resourceID,
		RepositoryName:    event.ResourceName,
		PullRequestNumber: number,
		BaseRef:           baseRef,
		MessageContent:    content,
	}
}

// selectReaction evaluates the workflow's optional condition and returns the
// catalog name of the selected reaction.
func selectReaction(row catalogRow, event TriggerEvent) string {
	if !row.ConditionName.Valid {
		return nullableName(row.TrueReactionName)
	}
	switch row.ConditionName.String {
	case mainBranchCondition:
		if event.BaseRef == mainBranch {
			return nullableName(row.TrueReactionName)
		}
		return nullableName(row.FalseReactionName)
	case messageContainsKeywordTrigger:
		keyword := strings.TrimSpace(nullableName(row.ConditionKeyword))
		if keyword != "" && strings.Contains(strings.ToLower(event.MessageContent), strings.ToLower(keyword)) {
			return nullableName(row.TrueReactionName)
		}
		return nullableName(row.FalseReactionName)
	default:
		// Unknown conditions must never cause a reaction to fire.
		return ""
	}
}

func nullableName(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}
