package components

// Tests for light_card.go: RenderBrightnessBar (fixed 10-segment), RenderRoomHeader,
// RenderLightCard, countOn.
//
// IMPORTANT (ROADMAP Phase T finding): light_card.go's RenderBrightnessBar is the
// FIXED 10-segment bar the UI actually renders (light cards, room panel, light list).
// It is DISTINCT from brightness_bar.go's RenderBrightnessBarStyled (parameterized
// width). Round 2 click-to-set hit-testing must target the bar that is actually on
// screen — see the two-implementation note before wiring G1/G2.
//
// Segment rule (RenderBrightnessBar): segments = pct/10, clamped to >=1 when pct>0.
// Off state => all empty, no filled segments regardless of pct.
//
// Light.Brightness is uint8 (0-254); BrightnessPct() = Brightness/254*100. Tests use
// lightAtPct (SetBrightnessPct) so percentages are the production conversion, not a
// raw uint8 that would silently mean something else.

import (
	"strings"
	"testing"

	"github.com/angristan/hue-tui/internal/models"
)

// lightAtPct builds a Light whose BrightnessPct() == pct via the production converter.
func lightAtPct(id, name string, on bool, pct int) *models.Light {
	l := &models.Light{ID: id, Name: name, On: on}
	l.SetBrightnessPct(pct)
	return l
}

func TestRenderBrightnessBar_Off(t *testing.T) {
	// Off: no filled segments regardless of pct. Empty count must match the 10-segment loop.
	for _, pct := range []int{0, 50, 100} {
		got := RenderBrightnessBar(pct, false)
		if strings.Contains(got, "█") {
			t.Errorf("off bar (pct=%d) contains filled segment", pct)
		}
		if n := strings.Count(got, "─"); n != 10 {
			t.Errorf("off bar (pct=%d): %d empty segments, want 10", pct, n)
		}
	}
}

func TestRenderBrightnessBar_Segments(t *testing.T) {
	cases := []struct {
		pct        int
		wantFilled int
	}{
		{100, 10}, // 100/10 = 10
		{50, 5},   // 50/10 = 5
		{10, 1},   // 10/10 = 1
		{9, 1},    // 9/10 = 0 -> clamp to 1 (pct>0)
		{1, 1},    // clamp to 1
		{0, 0},    // 0/10 = 0, NO clamp (pct==0)
	}
	for _, tc := range cases {
		got := RenderBrightnessBar(tc.pct, true)
		if n := strings.Count(got, "█"); n != tc.wantFilled {
			t.Errorf("bar(pct=%d,on=true): %d filled, want %d", tc.pct, n, tc.wantFilled)
		}
		// Filled + empty must always sum to the 10-segment width.
		if total := strings.Count(got, "█") + strings.Count(got, "─"); total != 10 {
			t.Errorf("bar(pct=%d): segment total %d, want 10", tc.pct, total)
		}
	}
}

func TestCountOn(t *testing.T) {
	room := &models.Room{Lights: []*models.Light{
		lightAtPct("1", "A", true, 50),
		lightAtPct("2", "B", false, 0),
		lightAtPct("3", "C", true, 100),
	}}
	if got := countOn(room); got != 2 {
		t.Errorf("countOn = %d, want 2", got)
	}
}

func TestRenderRoomHeader_AllOn(t *testing.T) {
	room := &models.Room{ID: "r1", Name: "Bedroom", Lights: []*models.Light{
		lightAtPct("1", "A", true, 50),
		lightAtPct("2", "B", true, 60),
	}}
	room.UpdateState()
	plain := ansiRe.ReplaceAllString(RenderRoomHeader(room), "")
	if !strings.Contains(plain, "Bedroom") {
		t.Error("header missing room name")
	}
	if !strings.Contains(plain, "(all on)") {
		t.Errorf("all-on room missing '(all on)': %q", plain)
	}
	if !strings.Contains(plain, "[2 lights]") {
		t.Errorf("header missing light count: %q", plain)
	}
}

func TestRenderRoomHeader_SomeOn(t *testing.T) {
	room := &models.Room{ID: "r1", Name: "Kitchen", Lights: []*models.Light{
		lightAtPct("1", "A", true, 50),
		lightAtPct("2", "B", false, 0),
		lightAtPct("3", "C", true, 60),
	}}
	room.UpdateState()
	plain := ansiRe.ReplaceAllString(RenderRoomHeader(room), "")
	if !strings.Contains(plain, "(2 on)") {
		t.Errorf("some-on room missing '(2 on)': %q", plain)
	}
	if strings.Contains(plain, "(all on)") {
		t.Error("some-on room must not say '(all on)'")
	}
}

func TestRenderRoomHeader_NoneOn(t *testing.T) {
	room := &models.Room{ID: "r1", Name: "Office", Lights: []*models.Light{
		lightAtPct("1", "A", false, 0),
	}}
	room.UpdateState()
	plain := ansiRe.ReplaceAllString(RenderRoomHeader(room), "")
	if strings.Contains(plain, "(all on)") || strings.Contains(plain, " on)") {
		t.Errorf("all-off room should have no on-status: %q", plain)
	}
	if !strings.Contains(plain, "[1 lights]") {
		t.Errorf("header missing light count: %q", plain)
	}
}

func TestRenderLightCard_Content(t *testing.T) {
	l := lightAtPct("1", "Kitchen", true, 50)
	plain := ansiRe.ReplaceAllString(RenderLightCard(l, false, 120), "")
	if !strings.Contains(plain, "Kitchen") {
		t.Error("card missing light name")
	}
	if !strings.Contains(plain, "50%") {
		t.Errorf("card missing brightness pct: %q", plain)
	}
	if !strings.Contains(plain, "●") {
		t.Error("on-light card missing ● status icon")
	}
}

func TestRenderLightCard_OffIcon(t *testing.T) {
	l := lightAtPct("1", "Kitchen", false, 50)
	plain := ansiRe.ReplaceAllString(RenderLightCard(l, false, 120), "")
	if !strings.Contains(plain, "○") {
		t.Error("off-light card missing ○ status icon")
	}
}

func TestRenderLightCard_ColorIndicator(t *testing.T) {
	// Color branch: light.Color != nil && light.On renders the ◆ indicator.
	// Default ColorMode (zero value) -> RGB() returns white; indicator must still appear.
	l := lightAtPct("1", "RGB", true, 50)
	l.Color = &models.Color{}
	plain := ansiRe.ReplaceAllString(RenderLightCard(l, false, 120), "")
	if !strings.Contains(plain, "◆") {
		t.Errorf("color light missing ◆ indicator: %q", plain)
	}
}

func TestRenderLightCard_NoPanicVariousWidths(t *testing.T) {
	// Card width clamps to [25,40]; content wraps but must never panic or render empty.
	l := lightAtPct("1", "A Very Long Light Name Here", true, 75)
	for _, w := range []int{0, 30, 60, 90, 120, 200} {
		got := RenderLightCard(l, w%2 == 0, w) // alternate selected/unselected
		if got == "" {
			t.Errorf("card empty at maxWidth=%d", w)
		}
	}
}
