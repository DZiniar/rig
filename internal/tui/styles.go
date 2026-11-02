package tui

import "github.com/charmbracelet/lipgloss"

// Styles is the single source of truth for the TUI palette and chrome.
// Colours adapt to light and dark terminals; nothing else in the package
// hardcodes a colour.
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

	rule      lipgloss.Style
	meta      lipgloss.Style
	modeAsk   lipgloss.Style
	modeRO    lipgloss.Style
	modeAllow lipgloss.Style
	caret     lipgloss.Style
	key       lipgloss.Style
}

func newStyles() styles {
	accent := lipgloss.AdaptiveColor{Light: "#6D28D9", Dark: "#A78BFA"}
	faint := lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#8B8B93"}
	good := lipgloss.AdaptiveColor{Light: "#047857", Dark: "#34D399"}
	bad := lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}
	edge := lipgloss.AdaptiveColor{Light: "#D4D4D8", Dark: "#3F3F46"}
	alert := lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FBBF24"}
	text := lipgloss.AdaptiveColor{Light: "#18181B", Dark: "#E4E4E7"}

	return styles{
		accent:    lipgloss.NewStyle().Foreground(accent).Bold(true),
		dim:       lipgloss.NewStyle().Foreground(faint),
		user:      lipgloss.NewStyle().Foreground(faint).Bold(true),
		assistant: lipgloss.NewStyle().Foreground(accent).Bold(true),
		tool:      lipgloss.NewStyle().Foreground(accent),
		ok:        lipgloss.NewStyle().Foreground(good),
		fail:      lipgloss.NewStyle().Foreground(bad),
		note:      lipgloss.NewStyle().Foreground(faint).Italic(true),
		errorText: lipgloss.NewStyle().Foreground(bad),
		title:     lipgloss.NewStyle().Bold(true).Foreground(text),
		box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(edge).
			Padding(0, 1),
		boxAlert: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(alert).
			Padding(0, 1),
		rule:      lipgloss.NewStyle().Foreground(edge),
		meta:      lipgloss.NewStyle().Foreground(faint),
		modeAsk:   lipgloss.NewStyle().Foreground(accent),
		modeRO:    lipgloss.NewStyle().Foreground(good),
		modeAllow: lipgloss.NewStyle().Foreground(alert),
		caret:     lipgloss.NewStyle().Foreground(accent),
		key:       lipgloss.NewStyle().Foreground(faint),
	}
}
