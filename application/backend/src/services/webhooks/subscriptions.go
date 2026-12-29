package webhooks

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"main.go/contracts"
	"main.go/services/discordchannels"
)

// findSubscription prevents duplicate webhooks for the same connection and
// resource.
func findSubscription(ctx context.Context, db *gorm.DB, connectionID uint, resourceID int64) (*WebhookSubscription, error) {
	var subscription WebhookSubscription
	query := db.WithContext(ctx).
		Where("service_connection_id = ? AND repository_id = ?", connectionID, resourceID).
		First(&subscription)
	if query.Error != nil {
		if errors.Is(query.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, query.Error
	}
	return &subscription, nil
}

// subscriptionsForEvent resolves subscriptions from the verified resource id,
// falling back to the resource name only when no id was delivered.
func subscriptionsForEvent(ctx context.Context, db *gorm.DB, event contracts.Event) ([]WebhookSubscription, error) {
	// Discord messages come from the Gateway, not from a repository webhook,
	// so they resolve through the per-user channel allowlist instead.
	if strings.EqualFold(event.Service, "Discord") {
		return discordSubscriptionsForEvent(ctx, db, event.ResourceID)
	}

	query := db.WithContext(ctx)
	resourceID, err := strconv.ParseInt(event.ResourceID, 10, 64)
	if err == nil && resourceID != 0 {
		query = query.Where("repository_id = ?", resourceID)
	} else if event.ResourceName != "" {
		query = query.Where("repository_name = ?", event.ResourceName)
	} else {
		return []WebhookSubscription{}, nil
	}

	subscriptions := make([]WebhookSubscription, 0)
	if err := query.Find(&subscriptions).Error; err != nil {
		return nil, fmt.Errorf("webhook subscription lookup failed: %w", err)
	}
	return subscriptions, nil
}

// discordSubscriptionsForEvent maps allowlisted Discord channels onto the same
// internal shape GitHub subscriptions use, so the worker can resolve the
// owning connection without knowing where the event came from.
func discordSubscriptionsForEvent(ctx context.Context, db *gorm.DB, channelID string) ([]WebhookSubscription, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(channelID), 10, 64)
	if err != nil || id == 0 {
		return []WebhookSubscription{}, nil
	}
	rows, err := discordchannels.ForChannel(ctx, db, id)
	if err != nil {
		return nil, fmt.Errorf("discord channel subscription lookup failed: %w", err)
	}
	subscriptions := make([]WebhookSubscription, 0, len(rows))
	for _, row := range rows {
		subscriptions = append(subscriptions, WebhookSubscription{
			ServiceConnectionID: row.ServiceConnectionID,
			RepositoryID:        row.ChannelID,
			RepositoryName:      row.ChannelName,
		})
	}
	return subscriptions, nil
}
