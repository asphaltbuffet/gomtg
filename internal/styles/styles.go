package styles

import "charm.land/lipgloss/v2"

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
//
// The colors are fixed so that they read on light and dark backgrounds alike. Do
// not use lipgloss/v2/compat for adaptive ones: importing it makes every command,
// even with --json, query the terminal at startup and wait for an answer.
func DefaultStyles() *Styles {
	return &Styles{
		Success: lipgloss.NewStyle().Foreground(lipgloss.Color("#009E73")),            // Wong green
		Error:   lipgloss.NewStyle().Foreground(lipgloss.Color("#D55E00")),            // Wong vermillion
		Warning: lipgloss.NewStyle().Foreground(lipgloss.Color("#E69F00")),            // Wong orange
		Key:     lipgloss.NewStyle().Foreground(lipgloss.Color("#0072B2")).Bold(true), // Wong blue
		Value:   lipgloss.NewStyle(),                                                  // the terminal's own text color
	}
}
