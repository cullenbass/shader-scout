package discord

import (
	"fmt"
	"strings"
	"time"

	"github.com/cullenbass/shader-scout/internal/bungie"
	"github.com/cullenbass/shader-scout/internal/scout"
	"github.com/bwmarrin/discordgo"
)

// BrightDustItemHash is the item hash for Bright Dust in Destiny 2.
// Verified against the live manifest: 2817410917 (the old 2415876716 no
// longer exists).
const BrightDustItemHash = 2817410917

// SilverItemHash is the item hash for Silver (premium currency) in Destiny 2.
const SilverItemHash = 3147280338

// buildEmbed constructs a Discord embed message from a list of shader alerts.
// It returns nil if there are no alerts.
//
// The embed uses a gold/amber color theme for the Bright Dust aesthetic,
// one field per shader showing name and cost, and a footer with a timestamp.
func buildEmbed(alerts []scout.ShaderAlert) *discordgo.MessageEmbed {
	if len(alerts) == 0 {
		return nil
	}

	// Collect unique vendor names for the title.
	vendorNames := make([]string, 0, len(alerts))
	seen := make(map[string]bool)
	for _, alert := range alerts {
		if !seen[alert.VendorName] {
			seen[alert.VendorName] = true
			vendorNames = append(vendorNames, alert.VendorName)
		}
	}

	var title string
	if len(vendorNames) == 1 {
		title = fmt.Sprintf("New Shaders Available at %s!", vendorNames[0])
	} else {
		title = fmt.Sprintf("New Shaders Available (%s)!", strings.Join(vendorNames, ", "))
	}

	// Build one field per shader alert.
	var fields []*discordgo.MessageEmbedField
	for _, alert := range alerts {
		shaderName := alert.Name
		if shaderName == "" {
			shaderName = fmt.Sprintf("Shader #%d", alert.ItemHash)
		}
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:   shaderName,
			Value:  formatCosts(alert.Costs),
			Inline: true,
		})
	}

	return &discordgo.MessageEmbed{
		Title:       title,
		Description: fmt.Sprintf("%d shader(s) you don't own are available for purchase.", len(alerts)),
		Color:       16753920, // Gold/amber color for Bright Dust theme
		Fields:      fields,
		Footer: &discordgo.MessageEmbedFooter{
			Text: "Shader Scout",
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// buildTestEmbed constructs a simple embed confirming the Discord setup works.
// It is used by the -test-message flag and does not contain any shader data.
func buildTestEmbed() *discordgo.MessageEmbed {
	return &discordgo.MessageEmbed{
		Title:       "Shader Scout — Test Message",
		Description: "Your Discord notification setup is working. This is a test message.",
		Color:       16753920, // Gold/amber color for Bright Dust theme
		Footer: &discordgo.MessageEmbedFooter{
			Text: "Shader Scout",
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// formatCosts converts a slice of cost items into a human-readable string.
// Known currencies (like Bright Dust) are named; unknown item hashes are shown
// as their raw hash value.
func formatCosts(costs []bungie.CostItem) string {
	parts := make([]string, 0, len(costs))
	for _, cost := range costs {
		switch cost.ItemHash {
		case BrightDustItemHash:
			parts = append(parts, fmt.Sprintf("%d Bright Dust", cost.Quantity))
		case SilverItemHash:
			parts = append(parts, fmt.Sprintf("%d Silver", cost.Quantity))
		default:
			parts = append(parts, fmt.Sprintf("%d x Item #%d", cost.Quantity, cost.ItemHash))
		}
	}
	if len(parts) == 0 {
		return "Free"
	}
	return strings.Join(parts, " + ")
}
