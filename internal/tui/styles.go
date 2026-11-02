package tui

import "github.com/charmbracelet/lipgloss"

type styles struct {
	accent    lipgloss.Style
	dim       lipgloss.Style
	user      lipgloss.Style
	assistant lipgloss.Style
	tool      lipgloss.Style
	ok        lipgloss.Style
	fail      lipgloss.Style
	note      lipgloss.Style
	errorText lipgloss.Style
	box       lipgloss.Style
	boxAlert  lipgloss.Style
	title     lipgloss.Style
}

func newStyles() styles {
	accent := lipgloss.AdaptiveColor{Light: "#6D28D9", Dark: "#A78BFA"}
	faint := lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#8B8B93"}
	good := lipgloss.AdaptiveColor{Light: "#047857", Dark: "#34D399"}
	bad := lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}
	edge := lipgloss.AdaptiveColor{Light: "#D4D4D8", Dark: "#3F3F46"}
	alert := lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FBBF24"}

	return styles{
		accent:    lipgloss.NewStyle().Foreground(accent).Bold(true),
		dim:       lipgloss.NewStyle().Foreground(faint),
		user:      lipgloss.NewStyle().Foreground(accent).Bold(true),
		assistant: lipgloss.NewStyle().Foreground(good).Bold(true),
		tool:      lipgloss.NewStyle().Foreground(accent),
		ok:        lipgloss.NewStyle().Foreground(good),
		fail:      lipgloss.NewStyle().Foreground(bad),
		note:      lipgloss.NewStyle().Foreground(faint).Italic(true),
		errorText: lipgloss.NewStyle().Foreground(bad),
		title:     lipgloss.NewStyle().Bold(true),
		box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(edge).
			Padding(0, 1),
		boxAlert: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(alert).
			Padding(0, 1),
	}
}
