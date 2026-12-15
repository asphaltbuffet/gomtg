package styles

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
)

// Styles holds all terminal display styles for gomtg.
// Access via DefaultStyles(); never construct directly.
type Styles struct {
	Success lipgloss.Style
	Error   lipgloss.Style
	Warning lipgloss.Style
	Key     lipgloss.Style
	Value   lipgloss.Style
}

// DefaultStyles returns the singleton Styles using the Wong colorblind-safe palette.
func DefaultStyles() *Styles {
	return &Styles{
		Success: lipgloss.NewStyle().Foreground(compat.AdaptiveColor{
			Light: lipgloss.Color("#009E73"), Dark: lipgloss.Color("#009E73"), // Wong green
		}),
		Error: lipgloss.NewStyle().Foreground(compat.AdaptiveColor{
			Light: lipgloss.Color("#D55E00"), Dark: lipgloss.Color("#D55E00"), // Wong vermillion
		}),
		Warning: lipgloss.NewStyle().Foreground(compat.AdaptiveColor{
			Light: lipgloss.Color("#E69F00"), Dark: lipgloss.Color("#E69F00"), // Wong orange
		}),
		Key: lipgloss.NewStyle().Foreground(compat.AdaptiveColor{
			Light: lipgloss.Color("#0072B2"), Dark: lipgloss.Color("#56B4E9"), // Wong blue
		}).Bold(true),
		Value: lipgloss.NewStyle().Foreground(compat.AdaptiveColor{
			Light: lipgloss.Color("#555555"), Dark: lipgloss.Color("#AAAAAA"),
		}),
	}
}
