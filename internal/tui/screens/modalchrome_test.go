package screens

import (
	"strings"
	"testing"

	"github.com/angristan/hue-tui/internal/models"
)

// TestModalsNarrowTerminal is the automated slice of the 80-column requirement:
// every modal must render title, rows and help at 80x24 without panicking.
// Pixel-verification (alignment, wrap sanity) stays a manual-matrix item.
func TestModalsNarrowTerminal(t *testing.T) {
	auto := NewAutomationsModel()
	auto.SetSize(80, 24)
	auto.SetAutomations([]*models.Automation{
		{ID: "a1", Name: "Weekday", Kind: "Wake-up", RoomID: "r1", Enabled: true, Schedule: "06:00 Weekdays", Fade: "30m fade-in"},
	}, []*models.Room{{ID: "r1", Name: "Bedroom"}})

	sc := NewScenesModel()
	sc.SetSize(80, 24)
	sc.SetScenes([]*models.Scene{
		{ID: "s1", Name: "Relax", RoomID: "r1"},
	}, []*models.Room{{ID: "r1", Name: "Bedroom"}})

	ctl := NewControlsModel()
	ctl.SetSize(80, 24)
	ctl.SetControls([]*models.ControlDevice{
		{ID: "d1", Name: "Tap", Buttons: []models.ControlButton{
			{Index: 1, Binding: "all_off", LastEvent: "short_release", Age: "2h"},
		}},
	})

	cases := []struct {
		name     string
		rendered string
		mustHave []string
	}{
		{"automations", auto.View(), []string{"Automations", "Weekday", "esc close"}},
		{"scenes", sc.View(), []string{"Scenes", "Relax", "esc"}},
		{"controls", ctl.View(), []string{"Controls", "Tap", "esc close"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, want := range tc.mustHave {
				if !strings.Contains(tc.rendered, want) {
					t.Errorf("narrow render missing %q", want)
				}
			}
		})
	}
}
