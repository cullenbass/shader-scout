package discord

import (
	"fmt"
	"time"

	"github.com/cullenbass/shader-scout/internal/bungie"
	"github.com/cullenbass/shader-scout/internal/scout"
	"github.com/bwmarrin/discordgo"
)

// BrightDustItemHash is the item hash for Bright Dust in Destiny 2.
const BrightDustItemHash = 2415876716

// buildEmbed constructs a Discord embed message from a list of shader alerts.
// It returns nil if there are no alerts.
//
// The embed uses a gold/amber color theme for the Bright Dust aesthetic,
// one field per shader showing name and cost, and a footer with a timestamp.
func buildEmbed(alerts []scout.ShaderAlert) *discordgo.MessageEmbed {
	if len(alerts) == 0 {
		return nil
	}

	// Determine vendor name from the first alert (alerts are grouped by vendor).
	vendorName := alerts[0].VendorName

	// Build one field per shader alert.
	var fields []*discordgo.MessageEmbedField
	for _, alert := range alerts {
		shaderName := alert.Name
		if shaderName == "" {
			shaderName = fmt.Sprintf("Shader #%d", alert.ItemHash)
		}
		fields = append(fields, &discordgo.MessageEmbedField{
			Name:    shaderName,
			Value:   formatCosts(alert.Costs),
			Inline:  true,
		})
	}

	return &discordgo.MessageEmbed{
		Title:       fmt.Sprintf("New Shaders Available at %s!", vendorName),
		Description: fmt.Sprintf("%d shader(s) you don't own are available for purchase.", len(alerts)),
		Color:       16753920, // Gold/amber color for Bright Dust theme
		Fields:      fields,
		Footer: &discordgo.MessageEmbedFooter{
			Text:    "Shader Scout",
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
		default:
			parts = append(parts, fmt.Sprintf("%d x Item #%d", cost.Quantity, cost.ItemHash))
		}
	}
	if len(parts) == 0 {
		return "Free"
	}
	return parts[0]
}
