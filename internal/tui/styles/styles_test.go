package styles

// Tests for GetBrightnessColor — the gradient dispatch every brightness bar uses
// (components.RenderBrightnessBar directly; RenderBrightnessBarStyled via
// getBrightnessColorForSegment). Contract:
//
//	segment in [1,10] AND brightness >= segment*10 -> that segment's gradient color
//	otherwise (below threshold, OR segment outside [1,10]) -> ColorSurfaceAlt
//
// This is the lower-level half of the bar-fill logic locked in the components tests;
// together they pin the visual contract Round 2 click-to-set will depend on.

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestGetBrightnessColor_AtThreshold(t *testing.T) {
	// brightness == segment*10 returns that segment's color (the >= is inclusive).
	cases := []struct {
		segment, brightness int
		want                lipgloss.Color
	}{
		{1, 10, ColorBrightness1},
		{5, 50, ColorBrightness5},
		{10, 100, ColorBrightness10},
	}
	for _, tc := range cases {
		if got := GetBrightnessColor(tc.segment, tc.brightness); got != tc.want {
			t.Errorf("GetBrightnessColor(%d,%d) = %v, want %v", tc.segment, tc.brightness, got, tc.want)
		}
	}
}

func TestGetBrightnessColor_BelowThreshold(t *testing.T) {
	// brightness < segment*10 -> ColorSurfaceAlt (the "empty" color).
	cases := []struct{ segment, brightness int }{
		{1, 9},
		{5, 49},
		{10, 99},
	}
	for _, tc := range cases {
		if got := GetBrightnessColor(tc.segment, tc.brightness); got != ColorSurfaceAlt {
			t.Errorf("GetBrightnessColor(%d,%d) = %v, want ColorSurfaceAlt", tc.segment, tc.brightness, got)
		}
	}
}

func TestGetBrightnessColor_FullBrightness(t *testing.T) {
	// brightness=100 >= every threshold -> all ten segments return their gradient color.
	grad := []lipgloss.Color{
		ColorBrightness1, ColorBrightness2, ColorBrightness3, ColorBrightness4, ColorBrightness5,
		ColorBrightness6, ColorBrightness7, ColorBrightness8, ColorBrightness9, ColorBrightness10,
	}
	for seg := 1; seg <= 10; seg++ {
		if got := GetBrightnessColor(seg, 100); got != grad[seg-1] {
			t.Errorf("GetBrightnessColor(%d,100) = %v, want %v", seg, got, grad[seg-1])
		}
	}
}

func TestGetBrightnessColor_OutOfRangeSegment(t *testing.T) {
	// segment outside [1,10] falls through the switch -> ColorSurfaceAlt, even when
	// brightness >= threshold (segment 0: threshold 0, comparison always true, but no
	// case matches). Guards the dispatch against a bad segment index.
	cases := []struct{ segment, brightness int }{
		{0, 50},   // threshold 0, 50>=0 true, no switch case -> Alt
		{0, 0},    // threshold 0, 0>=0 true -> Alt
		{11, 100}, // threshold 110, 100>=110 false -> Alt
		{11, 50},  // false -> Alt
		{-1, 50},  // threshold -10, true, no case -> Alt
	}
	for _, tc := range cases {
		if got := GetBrightnessColor(tc.segment, tc.brightness); got != ColorSurfaceAlt {
			t.Errorf("GetBrightnessColor(%d,%d) = %v, want ColorSurfaceAlt", tc.segment, tc.brightness, got)
		}
	}
}
