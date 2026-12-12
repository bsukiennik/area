package webhooks

import "time"

// WebhookSubscription records an AREA-managed webhook for any service. The
// repository_id/repository_name columns hold the service's resource identity.
// No tokens or webhook secrets are stored here.
type WebhookSubscription struct {
	ID                  uint      `json:"id" gorm:"column:id;primaryKey"`
	ServiceConnectionID uint      `json:"service_connection_id" gorm:"column:service_connection_id;uniqueIndex:idx_webhook_subscription_repo"`
	RepositoryID        int64     `json:"repository_id" gorm:"column:repository_id;uniqueIndex:idx_webhook_subscription_repo"`
	RepositoryName      string    `json:"repository_name" gorm:"column:repository_name"`
	WebhookID           int64     `json:"webhook_id" gorm:"column:webhook_id"`
	CreatedAt           time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt           time.Time `json:"updated_at" gorm:"column:updated_at"`
}

func (WebhookSubscription) TableName() string {
	return "webhook_subscriptions"
}

// createWebhookRequest is the AREA-side request body. Access tokens, webhook
// secrets, repository ids and webhook ids are never accepted from clients.
type createWebhookRequest struct {
	Target string   `json:"target"`
	Owner  string   `json:"owner"`
	Repo   string   `json:"repo"`
	Events []string `json:"events" binding:"required"`
}

// createWebhookResponse exposes only non-sensitive webhook information.
type createWebhookResponse struct {
	ID             uint      `json:"id"`
	WebhookID      int64     `json:"webhook_id"`
	RepositoryID   int64     `json:"repository_id"`
	RepositoryName string    `json:"repository_name"`
	Events         []string  `json:"events"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
}
