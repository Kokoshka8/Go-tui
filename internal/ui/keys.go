package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// etherlight glass bar: lavender brand on a translucent-navy strip.
var (
	glassBg    = lipgloss.Color("#161434")
	brandStyle = lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color("#b8a8ff")).
			Background(glassBg).
			Padding(0, 1)
	helpKeyStyle = lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.Color("#eef0ff")).
			Background(glassBg)
	helpDescStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7c7e9b")).
			Background(glassBg)
	helpFillStyle = lipgloss.NewStyle().Background(glassBg)
)

func helpBar(width int) string {
	left := brandStyle.Render("✦ go-tui")
	help := helpDescStyle.Render(" ") +
		helpKeyStyle.Render("q") + helpDescStyle.Render(" quit") +
		helpDescStyle.Render("  ·  ") +
		helpKeyStyle.Render("tab") + helpDescStyle.Render(" focus") +
		helpDescStyle.Render(" ")
	gap := width - lipgloss.Width(left) - lipgloss.Width(help)
	if gap < 0 {
		gap = 0
	}
	bar := left + helpFillStyle.Render(strings.Repeat(" ", gap)) + help
	return lipgloss.NewStyle().MaxWidth(width).Render(bar)
}
