package screens

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// isWheelEvent reports wheel buttons. MouseMsg is a defined type over
// MouseEvent: fields transfer, methods do not, so this stands in for IsWheel.
func isWheelEvent(m tea.MouseMsg) bool {
	return m.Button == tea.MouseButtonWheelUp || m.Button == tea.MouseButtonWheelDown
}

// Click geometry for mouse support (v1: click-to-select + wheel-scroll).
//
// Main list layout (see MainModel.View): line 0 is the header; the search bar
// occupies one line only while searching/filtering; the content block follows.
// Inside the block: one scroll-indicator line when scrolled, then per item from
// scrollOffset — rooms take a blank separator line (except the first visible
// item) plus a header line, lights take one line.
//
// Modals (scenes/automations/controls share chrome): title line, blank line,
// one line per flat-list row, blank line, help line; wrapped in a double border
// (1) plus padding (1). Centered via lipgloss.Place (top = floor((h-box)/2)).

// contentStartY returns the first content-block line in the main view.
// The search area always occupies a line (blank when inactive): header(0),
// search-or-blank(1), [search? blank(2)], content.
func contentStartY(searchActive bool) int {
	if searchActive {
		return 3
	}
	return 2
}

// contentRowToItem maps a content-block-relative Y to an item index, replaying
// the blank-line-before-room layout. Returns -1 for indicators, separators and
// blank space (clicks there select nothing).
func contentRowToItem(items []listItem, scrollOffset int, y int) int {
	line := 0
	if scrollOffset > 0 {
		if y == 0 {
			return -1
		}
		line = 1
	}
	for idx := scrollOffset; idx < len(items); idx++ {
		if items[idx].isRoom && idx > scrollOffset {
			if y == line {
				return -1
			}
			line++
		}
		if y == line {
			return idx
		}
		line++
	}
	return -1
}

// Modal clicks are resolved against the RENDERED modal, never a geometry
// formula. LipGloss margins, padding, centering and help-line wraps make the
// box taller than any parts list predicts (proven the hard way); walking the
// output is immune to all of it. Rows above the help/form lines map in order;
// everything else misses.

// modalRowAtY maps a screen Y to a flat-list row by walking the rendered modal
// from its title. Non-blank content lines after the title count as rows in
// order (headers included); blanks, borders, help and form lines miss.
func modalRowAtY(rendered, title string, rowCount int, y int) int {
	lines := strings.Split(rendered, "\n")
	titleAt := -1
	for i, line := range lines {
		if strings.Contains(line, title) {
			titleAt = i
			break
		}
	}
	if titleAt < 0 {
		return -1
	}
	row := -1
	for i := titleAt + 1; i < len(lines); i++ {
		// Centered modal: strip centering spaces FIRST (they shield the
		// borders), then borders, then inner padding. Border-only lines
		// (╔═╗) reduce to empty and skip like blanks.
		inner := strings.Trim(strings.Trim(strings.Trim(lines[i], " "), "║│╔╗╚╝═─"), " ")
		if inner == "" {
			continue
		}
		row++
		if row >= rowCount {
			return -1
		}
		if i == y {
			return row
		}
	}
	return -1
}
