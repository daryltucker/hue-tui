package components

// Tests for RenderHeader.
//
// The header is the top chrome of every main-list render. Round 1 G15 smoke-tests
// it at 80 cols; these tests lock its contract so render-walk hit-testing (mouse)
// and width math don't silently regress.

import (
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// ansiRe strips SGR escape sequences so tests can assert on visible text.
var ansiRe = regexp.MustCompile("\x1b\\[[0-9;]*m")

func TestRenderHeader_ContainsTitle(t *testing.T) {
	got := RenderHeader(80, "Connected")
	if !strings.Contains(got, "Hue CLI") {
		t.Error("header missing 'Hue CLI' title")
	}
}

func TestRenderHeader_ContainsStatus(t *testing.T) {
	got := RenderHeader(80, "Connected")
	if !strings.Contains(got, "Connected") {
		t.Error("header missing status text 'Connected'")
	}
}

func TestRenderHeader_EmptyStatusShowsDisconnected(t *testing.T) {
	// Empty status → "Disconnected" (error-styled). This is the bridge-down signal.
	got := RenderHeader(80, "")
	if !strings.Contains(got, "Disconnected") {
		t.Error("empty status should render 'Disconnected'")
	}
	if strings.Contains(got, "Connected") && !strings.Contains(got, "Disconnected") {
		t.Error("unexpected: 'Connected' without 'Disconnected'")
	}
}

func TestRenderHeader_NarrowWidthNoPanic(t *testing.T) {
	// Very narrow terminal: spacing clamps to 0 and lipgloss WRAPS the over-wide
	// content to multiple lines. FINDING (2026-12-05): below ~24 cols the header
	// wraps and can split "Hue CLI"/"Connected" across lines (w=5 renders
	// "Hue\nCLI"). Contract asserted here is robustness only: no panic, non-empty.
	// Title/status contiguity is locked at usable widths by the test below.
	got := RenderHeader(5, "Connected")
	if got == "" {
		t.Error("narrow header (width 5) rendered empty")
	}
}

func TestRenderHeader_SingleLineAtUsableWidths(t *testing.T) {
	// Characterization: at the app's hard 80-col requirement (and wider) the header
	// is a single line. Verified: 24/40/80/120 render one line; w<=20 wraps to two.
	for _, w := range []int{24, 40, 80, 120} {
		plain := ansiRe.ReplaceAllString(RenderHeader(w, "Connected"), "")
		if strings.Contains(plain, "\n") {
			t.Errorf("header at width %d wrapped to multiple lines: %q", w, plain)
		}
	}
}

func TestRenderHeader_ZeroWidthNoPanic(t *testing.T) {
	// Degenerate: width=0. Should not panic.
	got := RenderHeader(0, "OK")
	_ = got // just exercising the no-panic path
}

func TestRenderHeader_WidthAt80(t *testing.T) {
	// The header uses lipgloss Width(width) which pads to exactly `width` visible
	// cells. Verify at the hard 80-col requirement.
	got := RenderHeader(80, "Connected")
	w := lipgloss.Width(got)
	if w != 80 {
		t.Errorf("header width at 80-col: got %d, want 80", w)
	}
}

func TestRenderHeader_WidthAt120(t *testing.T) {
	got := RenderHeader(120, "Connected")
	w := lipgloss.Width(got)
	if w != 120 {
		t.Errorf("header width at 120-col: got %d, want 120", w)
	}
}

func TestRenderHeader_StatusOnRight(t *testing.T) {
	// Status text must appear AFTER the title in the rendered string (left-aligned title,
	// right-aligned status). Verify ordering by index.
	got := RenderHeader(80, "Connected")
	titleIdx := strings.Index(got, "Hue CLI")
	statusIdx := strings.Index(got, "Connected")
	if titleIdx < 0 || statusIdx < 0 {
		t.Fatalf("missing title or status in render")
	}
	if titleIdx > statusIdx {
		t.Errorf("title (idx %d) appears after status (idx %d) — layout inverted", titleIdx, statusIdx)
	}
}
