// Package discordchannels stores the per-user allowlist of Discord channels
// whose messages may trigger AREA workflows. Discord's Gateway delivers every
// message in the guilds where the bot is installed; this table is what scopes
// those events to a single AREA user and channel. No credentials are stored.
package discordchannels

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Subscription is one channel enabled by a Discord connection.
type Subscription struct {
	ID                  uint      `json:"id" gorm:"column:id;primaryKey"`
	ServiceConnectionID uint      `json:"-" gorm:"column:service_connection_id;uniqueIndex:idx_discord_channel_connection"`
	GuildID             int64     `json:"guild_id" gorm:"column:guild_id"`
	ChannelID           int64     `json:"channel_id" gorm:"column:channel_id;uniqueIndex:idx_discord_channel_connection"`
	ChannelName         string    `json:"channel_name" gorm:"column:channel_name"`
	CreatedAt           time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt           time.Time `json:"updated_at" gorm:"column:updated_at"`
}

func (Subscription) TableName() string { return "discord_channel_subscriptions" }

// Add inserts or refreshes a channel subscription for a connection.
func Add(ctx context.Context, db *gorm.DB, connectionID uint, guildID, channelID int64, channelName string) error {
	row := Subscription{
		ServiceConnectionID: connectionID,
		GuildID:             guildID,
		ChannelID:           channelID,
		ChannelName:         channelName,
	}
	return db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "service_connection_id"},
			{Name: "channel_id"},
		},
		DoUpdates: clause.AssignmentColumns([]string{"guild_id", "channel_name", "updated_at"}),
	}).Create(&row).Error
}

// ListForUser returns the channels enabled by the user's Discord connection.
func ListForUser(ctx context.Context, db *gorm.DB, userID uint) ([]Subscription, error) {
	rows := make([]Subscription, 0)
	err := db.WithContext(ctx).
		Table("discord_channel_subscriptions AS dc").
		Select("dc.id, dc.service_connection_id AS service_connection_id, dc.guild_id, dc.channel_id, dc.channel_name, dc.created_at, dc.updated_at").
		Joins("JOIN service_connections AS sc ON sc.id = dc.service_connection_id").
		Where("sc.user_id = ?", userID).
		Order("dc.channel_name, dc.channel_id").
		Scan(&rows).Error
	return rows, err
}

// Remove deletes a channel subscription owned by a connection.
func Remove(ctx context.Context, db *gorm.DB, connectionID uint, channelID int64) error {
	return db.WithContext(ctx).
		Where("service_connection_id = ? AND channel_id = ?", connectionID, channelID).
		Delete(&Subscription{}).Error
}

// IsAllowed reports whether a channel is enabled by any user. The Gateway
// listener checks this before queueing an event, so unrelated guild traffic
// never reaches the worker.
func IsAllowed(ctx context.Context, db *gorm.DB, channelID int64) (bool, error) {
	var count int64
	err := db.WithContext(ctx).Model(&Subscription{}).
		Where("channel_id = ?", channelID).Limit(1).Count(&count).Error
	return count > 0, err
}

// ForChannel returns every subscription that opted into a channel. The worker
// uses the connection ids to find the owning users and their workflows.
func ForChannel(ctx context.Context, db *gorm.DB, channelID int64) ([]Subscription, error) {
	rows := make([]Subscription, 0)
	err := db.WithContext(ctx).Where("channel_id = ?", channelID).Find(&rows).Error
	return rows, err
}

// ErrInvalidChannel is returned for ids that are not Discord snowflakes.
var ErrInvalidChannel = errors.New("invalid discord channel id")
