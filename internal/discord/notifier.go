package discord

import (
	"fmt"

	"github.com/cullenbass/shader-scout/internal/scout"
	"github.com/bwmarrin/discordgo"
)

// Notifier wraps a Discord bot session and target user for sending DM notifications.
type Notifier struct {
	session *discordgo.Session
	userID  string
}

// NewNotifier creates a Discord notifier, opens a WebSocket connection with the
// given bot token, and verifies that the target user exists.
func NewNotifier(token, userID string) (*Notifier, error) {
	sess, err := discordgo.New(token)
	if err != nil {
		return nil, fmt.Errorf("create discord session: %w", err)
	}

	// Open the WebSocket connection.
	if err := sess.Open(); err != nil {
		return nil, fmt.Errorf("open discord connection: %w", err)
	}

	// // Verify the user exists.
	// _, err = sess.User(userID)
	// if err != nil {
	// 	sess.Close()
	// 	return nil, fmt.Errorf("access user %s: %w", userID, err)
	// }

	return &Notifier{
		session: sess,
		userID:  userID,
	}, nil
}

// Close shuts down the Discord bot session.
func (n *Notifier) Close() {
	n.session.Close()
}

// Send constructs a Discord embed from the given shader alerts and sends it
// to the configured channel. If there are no alerts, it returns nil (nothing
// to send).
func (n *Notifier) Send(alerts []scout.ShaderAlert) error {
	embed := buildEmbed(alerts)
	if embed == nil {
		return nil
	}

	// Create (or retrieve) a private DM channel with the target user.
	ch, err := n.session.UserChannelCreate(n.userID)
	if err != nil {
		return fmt.Errorf("create DM channel: %w", err)
	}

	_, err = n.session.ChannelMessageSendComplex(ch.ID, &discordgo.MessageSend{
		Embed: embed,
	})
	if err != nil {
		return fmt.Errorf("send discord message: %w", err)
	}

	return nil
}
