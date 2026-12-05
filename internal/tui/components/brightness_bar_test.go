package components

// Tests for RenderBrightnessBarStyled / RenderVerticalBrightnessBar.
//
// WHY THESE MATTER FOR THE CAMPAIGN:
// Round 2 (G1/G2) adds click-to-set on brightness bars. The hit-testing math
// will count rendered █ vs ─ segments to map X → brightness pct. These tests
// lock the segment-count contract so Round 2 can depend on it.
//
// Segment rule (from source): segments = (brightness * Width) / 100, clamped
// to ≥1 when brightness > 0. Off state: all ─, no █ regardless of brightness.

import (
	"strings"
	"testing"
)

func TestDefaultBrightnessBarStyle(t *testing.T) {
	s := DefaultBrightnessBarStyle()
	if s.Width != 10 {
		t.Errorf("Width = %d, want 10", s.Width)
	}
	if s.ShowPercent {
		t.Error("ShowPercent = true, want false")
	}
	if s.Vertical {
		t.Error("Vertical = true, want false")
	}
}

func TestRenderBrightnessBarStyled_Off(t *testing.T) {
	// Off: no filled segments regardless of brightness value.
	style := BrightnessBarStyle{Width: 10}
	for _, brightness := range []int{0, 50, 100} {
		got := RenderBrightnessBarStyled(brightness, false, style)
		if strings.Contains(got, "█") {
			t.Errorf("off bar (brightness=%d) contains █", brightness)
		}
		if n := strings.Count(got, "─"); n != 10 {
			t.Errorf("off bar (brightness=%d): %d empty segments, want 10", brightness, n)
		}
	}
}

func TestRenderBrightnessBarStyled_Full(t *testing.T) {
	style := BrightnessBarStyle{Width: 10}
	got := RenderBrightnessBarStyled(100, true, style)
	if n := strings.Count(got, "█"); n != 10 {
		t.Errorf("100%% bar (width 10): %d filled, want 10", n)
	}
	if n := strings.Count(got, "─"); n != 0 {
		t.Errorf("100%% bar: %d empty, want 0", n)
	}
}

func TestRenderBrightnessBarStyled_Half(t *testing.T) {
	style := BrightnessBarStyle{Width: 10}
	got := RenderBrightnessBarStyled(50, true, style)
	if n := strings.Count(got, "█"); n != 5 {
		t.Errorf("50%% bar (width 10): %d filled, want 5", n)
	}
	if n := strings.Count(got, "─"); n != 5 {
		t.Errorf("50%% bar (width 10): %d empty, want 5", n)
	}
}

func TestRenderBrightnessBarStyled_MinOneSegment(t *testing.T) {
	// brightness=1, width=10: segments = (1*10)/100 = 0, but brightness>0 → clamp to 1.
	// This is the load-bearing edge for click-to-set: a 1% bar must still show one █.
	style := BrightnessBarStyle{Width: 10}
	got := RenderBrightnessBarStyled(1, true, style)
	if n := strings.Count(got, "█"); n != 1 {
		t.Errorf("brightness=1 width=10: %d filled, want 1 (min-one-segment)", n)
	}
}

func TestRenderBrightnessBarStyled_ZeroOn(t *testing.T) {
	// brightness=0, on=true: segments=0 AND brightness is NOT >0 → no clamp → 0 filled.
	// Distinct from brightness=1 which clamps to 1.
	style := BrightnessBarStyle{Width: 10}
	got := RenderBrightnessBarStyled(0, true, style)
	if n := strings.Count(got, "█"); n != 0 {
		t.Errorf("brightness=0 on=true: %d filled, want 0 (no clamp at zero)", n)
	}
}

func TestRenderBrightnessBarStyled_WidthOne(t *testing.T) {
	// Degenerate width: only one segment possible.
	style := BrightnessBarStyle{Width: 1}
	got := RenderBrightnessBarStyled(100, true, style)
	if n := strings.Count(got, "█"); n != 1 {
		t.Errorf("width=1 brightness=100: %d filled, want 1", n)
	}
	got = RenderBrightnessBarStyled(0, true, style)
	if n := strings.Count(got, "█"); n != 0 {
		t.Errorf("width=1 brightness=0: %d filled, want 0", n)
	}
}

func TestRenderBrightnessBarStyled_WideBar(t *testing.T) {
	// Realistic wide bar (e.g. panel at 40 cells): 75% → 30 filled.
	style := BrightnessBarStyle{Width: 40}
	got := RenderBrightnessBarStyled(75, true, style)
	if n := strings.Count(got, "█"); n != 30 {
		t.Errorf("75%% bar (width 40): %d filled, want 30", n)
	}
}

func TestRenderVerticalBrightnessBar_Off(t *testing.T) {
	got := RenderVerticalBrightnessBar(100, false, 5)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 5 {
		t.Fatalf("off vertical bar: %d lines, want 5", len(lines))
	}
	for i, l := range lines {
		if strings.Contains(l, "█") {
			t.Errorf("off vertical bar line %d contains █", i)
		}
	}
}

func TestRenderVerticalBrightnessBar_Half(t *testing.T) {
	// height=10, brightness=50 → segments=5. Fill is bottom-up (i from height→1,
	// fill when i<=segments), so the LAST 5 lines are filled.
	got := RenderVerticalBrightnessBar(50, true, 10)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if len(lines) != 10 {
		t.Fatalf("vertical bar: %d lines, want 10", len(lines))
	}
	filled := 0
	for _, l := range lines {
		if strings.Contains(l, "█") {
			filled++
		}
	}
	if filled != 5 {
		t.Errorf("50%% vertical (height 10): %d filled, want 5", filled)
	}
	// Filled lines must be the bottom half (lines 5..9), not the top.
	for i := 0; i < 5; i++ {
		if strings.Contains(lines[i], "█") {
			t.Errorf("vertical bar: top-half line %d is filled (should be empty)", i)
		}
	}
}

func TestRenderVerticalBrightnessBar_MinOne(t *testing.T) {
	// brightness=1, height=10: segments=(1*10)/100=0, clamp to 1 → exactly one █ at bottom.
	got := RenderVerticalBrightnessBar(1, true, 10)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	filled := 0
	for _, l := range lines {
		if strings.Contains(l, "█") {
			filled++
		}
	}
	if filled != 1 {
		t.Errorf("brightness=1 height=10: %d filled, want 1", filled)
	}
}

func TestRenderVerticalBrightnessBar_Full(t *testing.T) {
	got := RenderVerticalBrightnessBar(100, true, 8)
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	filled := 0
	for _, l := range lines {
		if strings.Contains(l, "█") {
			filled++
		}
	}
	if filled != 8 {
		t.Errorf("100%% vertical (height 8): %d filled, want 8", filled)
	}
}

func TestGetBrightnessColorForSegment_Clamp(t *testing.T) {
	// Unexported but same-package: verify clamping doesn't panic and returns a color.
	// segment=0 → clamps to 1; segment=total+5 → clamps to 10.
	c0 := getBrightnessColorForSegment(0, 10, 50)
	if c0 == "" {
		t.Error("segment 0 (clamp→1): empty color")
	}
	cHi := getBrightnessColorForSegment(15, 10, 50)
	if cHi == "" {
		t.Error("segment 15/10 (clamp→10): empty color")
	}
	cMid := getBrightnessColorForSegment(5, 10, 50)
	if cMid == "" {
		t.Error("segment 5/10: empty color")
	}
}
