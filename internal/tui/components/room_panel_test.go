package components

// Tests for room_panel.go: RenderRoomPanel, RenderRoomControl, RenderLightList, truncate.
//
// These render the room detail panel and the narrow-display light list. The selection
// cursor ("> " vs "  ") and the All On/All Off toggle label are the load-bearing
// behaviors; both feed keyboard/mouse interaction in later rounds.

import (
	"strings"
	"testing"

	"github.com/angristan/hue-tui/internal/models"
)

func TestTruncate(t *testing.T) {
	// truncate uses BYTE length (len(s)), so these are ASCII-only by design.
	cases := []struct {
		in     string
		maxLen int
		want   string
	}{
		{"hello", 10, "hello"},         // shorter than max -> unchanged
		{"hello", 5, "hello"},          // exactly max -> unchanged
		{"hello", 4, "h..."},           // maxLen>=4 -> s[:1]+"..."
		{"hello", 3, "hel"},            // maxLen<4  -> s[:3] (no ellipsis)
		{"hello world", 8, "hello..."}, // s[:5]+"..."
	}
	for _, tc := range cases {
		if got := truncate(tc.in, tc.maxLen); got != tc.want {
			t.Errorf("truncate(%q,%d) = %q, want %q", tc.in, tc.maxLen, got, tc.want)
		}
	}
}

func TestRenderRoomControl_ToggleLabelAllOn(t *testing.T) {
	// Room NOT all-on -> button reads "All On".
	room := &models.Room{ID: "r1", Name: "Kitchen", Lights: []*models.Light{
		lightAtPct("1", "A", true, 50),
		lightAtPct("2", "B", false, 0),
	}}
	room.UpdateState()
	plain := ansiRe.ReplaceAllString(RenderRoomControl(room, false), "")
	if !strings.Contains(plain, "All On") {
		t.Errorf("room not all-on should show 'All On': %q", plain)
	}
	if !strings.Contains(plain, "Kitchen") {
		t.Error("control missing room name")
	}
}

func TestRenderRoomControl_ToggleLabelAllOff(t *testing.T) {
	// Room ALL on -> button reads "All Off".
	room := &models.Room{ID: "r1", Name: "Kitchen", Lights: []*models.Light{
		lightAtPct("1", "A", true, 50),
		lightAtPct("2", "B", true, 60),
	}}
	room.UpdateState()
	plain := ansiRe.ReplaceAllString(RenderRoomControl(room, false), "")
	if !strings.Contains(plain, "All Off") {
		t.Errorf("all-on room should show 'All Off': %q", plain)
	}
}

func TestRenderRoomControl_BrightnessWhenAnyOn(t *testing.T) {
	// AnyOn -> average-brightness bar appended (filled segments present for avg>0).
	room := &models.Room{ID: "r1", Name: "Kitchen", Lights: []*models.Light{
		lightAtPct("1", "A", true, 50),
	}}
	room.UpdateState()
	got := RenderRoomControl(room, false)
	if !strings.Contains(got, "█") {
		t.Error("any-on room control missing brightness bar")
	}
}

func TestRenderLightList_Selection(t *testing.T) {
	// Selected row gets "> " cursor; unselected rows get "  ".
	l1 := lightAtPct("1", "LampA", true, 50)
	l2 := lightAtPct("2", "LampB", false, 0)
	plain := ansiRe.ReplaceAllString(RenderLightList([]*models.Light{l1, l2}, "1", 80), "")
	lines := strings.Split(strings.TrimRight(plain, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2", len(lines))
	}
	if !strings.HasPrefix(lines[0], "> ") {
		t.Errorf("selected row prefix %q, want '> '", lines[0])
	}
	if !strings.HasPrefix(lines[1], "  ") {
		t.Errorf("unselected row prefix %q, want '  '", lines[1])
	}
}

func TestRenderLightList_StatusIcons(t *testing.T) {
	// On light -> ●, off light -> ○.
	l1 := lightAtPct("1", "LampA", true, 50)
	l2 := lightAtPct("2", "LampB", false, 0)
	plain := ansiRe.ReplaceAllString(RenderLightList([]*models.Light{l1, l2}, "", 80), "")
	lines := strings.Split(strings.TrimRight(plain, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2", len(lines))
	}
	if !strings.Contains(lines[0], "●") {
		t.Errorf("on-light row missing ●: %q", lines[0])
	}
	if !strings.Contains(lines[1], "○") {
		t.Errorf("off-light row missing ○: %q", lines[1])
	}
}

func TestRenderRoomPanel_Content(t *testing.T) {
	// Panel = room header + light cards (3 per row). 4 lights -> header + 2 card rows.
	room := &models.Room{ID: "r1", Name: "Bedroom", Lights: []*models.Light{
		lightAtPct("1", "Alpha", true, 50),
		lightAtPct("2", "Beta", false, 0),
		lightAtPct("3", "Gamma", true, 75),
		lightAtPct("4", "Delta", false, 0),
	}}
	room.UpdateState()
	plain := ansiRe.ReplaceAllString(RenderRoomPanel(room, "1", 120), "")
	if !strings.Contains(plain, "Bedroom") {
		t.Error("panel missing room name")
	}
	for _, name := range []string{"Alpha", "Beta", "Gamma", "Delta"} {
		if !strings.Contains(plain, name) {
			t.Errorf("panel missing light %q", name)
		}
	}
}

func TestRenderRoomPanel_NoPanicNarrow(t *testing.T) {
	// Narrow width: panel style is Width(width-4); cards clamp to min 25. Must not panic.
	room := &models.Room{ID: "r1", Name: "R", Lights: []*models.Light{
		lightAtPct("1", "A", true, 50),
	}}
	room.UpdateState()
	got := RenderRoomPanel(room, "1", 20)
	if got == "" {
		t.Error("narrow panel rendered empty")
	}
}
