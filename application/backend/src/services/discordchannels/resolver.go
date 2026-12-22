package discordchannels

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

// ChannelResolver verifies that the bot can see a channel and returns its
// identity. Keeping it as an interface makes the HTTP handlers testable
// without contacting Discord.
type ChannelResolver interface {
	Channel(ctx context.Context, channelID string) (guildID, id int64, name string, err error)
}

// DiscordResolver resolves channels with a short-lived REST-only Discord
// session using the server-side bot token.
type DiscordResolver struct {
	token string
}

func NewDiscordResolver(token string) *DiscordResolver {
	return &DiscordResolver{token: token}
}

func (r *DiscordResolver) Channel(_ context.Context, channelID string) (int64, int64, string, error) {
	if r == nil || r.token == "" {
		return 0, 0, "", errors.New("discord bot token is not configured")
	}
	session, err := discordgo.New("Bot " + r.token)
	if err != nil {
		return 0, 0, "", err
	}
	session.Client = &http.Client{Timeout: 5 * time.Second}

	channel, err := session.Channel(channelID)
	if err != nil {
		return 0, 0, "", errors.New("discord channel not found or not visible to the bot")
	}
	id, err := strconv.ParseInt(channel.ID, 10, 64)
	if err != nil || id == 0 {
		return 0, 0, "", errors.New("discord returned an invalid channel id")
	}
	guildID, err := strconv.ParseInt(channel.GuildID, 10, 64)
	if err != nil || guildID == 0 {
		return 0, 0, "", errors.New("discord channel does not belong to a guild")
	}
	name := strings.TrimSpace(channel.Name)
	if name == "" {
		name = channel.ID
	}
	return guildID, id, name, nil
}
