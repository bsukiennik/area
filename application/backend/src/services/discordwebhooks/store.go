// Package discordwebhooks stores the credentials of Discord channel webhooks
// installed for AREA users. The token is a secret: it is persisted so reactions
// can post messages, but it is never serialized to an API response or a log.
package discordwebhooks

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Webhook is one AREA-managed Discord incoming webhook. One webhook per
// connection and channel; the webhook itself lives in Discord, only its
// credential is kept here.
type Webhook struct {
	ID                  uint      `json:"-" gorm:"column:id;primaryKey"`
	ServiceConnectionID uint      `json:"-" gorm:"column:service_connection_id;uniqueIndex:idx_discord_webhook_connection"`
	ChannelID           int64     `json:"-" gorm:"column:channel_id;uniqueIndex:idx_discord_webhook_connection"`
	ChannelName         string    `json:"-" gorm:"column:channel_name"`
	DiscordWebhookID    int64     `json:"-" gorm:"column:webhook_id"`
	Token               string    `json:"-" gorm:"column:webhook_token"`
	CreatedAt           time.Time `json:"-" gorm:"column:created_at"`
	UpdatedAt           time.Time `json:"-" gorm:"column:updated_at"`
}

func (Webhook) TableName() string { return "discord_webhooks" }

// Save records the webhook token returned by Discord after a successful
// creation. Uniqueness is enforced by the database as well as the index tag.
func Save(ctx context.Context, db *gorm.DB, connectionID uint, channelID int64, channelName string, webhookID int64, token string) error {
	row := Webhook{
		ServiceConnectionID: connectionID,
		ChannelID:           channelID,
		ChannelName:         channelName,
		DiscordWebhookID:    webhookID,
		Token:               token,
	}
	return db.WithContext(ctx).Create(&row).Error
}

// OwnedWebhook is the minimal credential a reaction needs to post a message.
type OwnedWebhook struct {
	DiscordWebhookID int64
	Token            string
}

// LatestForUser returns the most recently installed Discord webhook of a
// user. Reactions use it as the default target because the workflow model has
// no per-node configuration yet.
func LatestForUser(ctx context.Context, db *gorm.DB, userID uint) (*OwnedWebhook, error) {
	var row OwnedWebhook
	err := db.WithContext(ctx).
		Table("discord_webhooks AS dw").
		Select("dw.webhook_id AS discord_webhook_id, dw.webhook_token AS token").
		Joins("JOIN service_connections AS sc ON sc.id = dw.service_connection_id").
		Where("sc.user_id = ?", userID).
		Order("dw.id DESC").
		Limit(1).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.Token == "" || row.DiscordWebhookID == 0 {
		return nil, nil
	}
	return &row, nil
}
