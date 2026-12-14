package webhooks

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"gorm.io/gorm"
	"main.go/contracts"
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
