package screens

import (
	"strings"

	"github.com/angristan/hue-tui/internal/tui/styles"
	"github.com/charmbracelet/lipgloss"
)

// modalFrame wraps prebuilt content in the standard modal frame + centering.
// Use it when a dialog body is too bespoke for modalChrome (forms, confirms):
// the width clamp and placement stay shared, so narrow-terminal behavior is one.
func modalFrame(screenW, screenH int, content string) string {
	// Responsive width (60-80% of screen, 40-60 chars).
	modalWidth := screenW * 70 / 100
	if modalWidth < 40 {
		modalWidth = 40
	}
	if modalWidth > 60 {
		modalWidth = 60
	}
	modal := styles.StyleModal.Width(modalWidth).Render(content)

	// Center in screen.
	return lipgloss.Place(screenW, screenH, lipgloss.Center, lipgloss.Center, modal)
}

// All "\n" handling lives here, audited once: NEVER render a trailing newline
// inside a styled Render (LipGloss pads the empty line after it, indenting the
// next row — the panel-indent saga). Callers compose row strings; this frames
// title, rows, extras (forms, confirms), help, and centering identically.
func modalChrome(screenW, screenH int, title, emptyText, help string, rows, extras []string) string {
	var b strings.Builder
	b.WriteString(styles.StyleModalTitle.Render(title))
	b.WriteString("\n\n")
	if len(rows) == 0 {
		b.WriteString(styles.StyleTextMuted.Render(emptyText))
		b.WriteString("\n")
	}
	for _, r := range rows {
		b.WriteString(r)
		b.WriteString("\n")
	}
	for _, x := range extras {
		b.WriteString(x)
	}
	b.WriteString("\n")
	b.WriteString(styles.StyleHelp.Render(help))

	// Responsive width (60-80% of screen, 40-60 chars).
	modalWidth := screenW * 70 / 100
	if modalWidth < 40 {
		modalWidth = 40
	}
	if modalWidth > 60 {
		modalWidth = 60
	}
	modal := styles.StyleModal.Width(modalWidth).Render(b.String())

	// Center in screen.
	return lipgloss.Place(screenW, screenH, lipgloss.Center, lipgloss.Center, modal)
}
