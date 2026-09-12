package screens

import (
	"strings"
	"testing"

	"github.com/angristan/hue-tui/internal/models"
	"github.com/angristan/hue-tui/internal/tui/messages"
	tea "github.com/charmbracelet/bubbletea"
)

func testScenesModel() ScenesModel {
	m := NewScenesModel()
	m.SetSize(120, 40)
	m.SetScenes([]*models.Scene{
		{ID: "s1", Name: "Relax", RoomID: "r1"},
		{ID: "s2", Name: "Energize", RoomID: "r1", IsDynamic: true},
	}, []*models.Room{{ID: "r1", Name: "Living Room"}})
	return m
}

func TestScenesScreen_Keys(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		msg  string
	}{
		{"enter activates", []string{"enter"}, "activate"},
		{"d recalls dynamically", []string{"d"}, "dynamic"},
		{"esc closes", []string{"esc"}, "hide"},
		{"s closes", []string{"s"}, "hide"},
		{"q closes", []string{"q"}, "hide"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := testScenesModel()
			var c tea.Cmd
			for _, k := range tc.keys {
				var updated ScenesModel
				updated, c = m.Update(pressKey(k))
				m = updated
			}
			got := ""
			if c != nil {
				switch c().(type) {
				case messages.SceneActivatedMsg:
					got = "activate"
				case messages.SceneDynamicMsg:
					got = "dynamic"
				case messages.HideScenesMsg:
					got = "hide"
				default:
					got = "other"
				}
			}
			if got != tc.msg {
				t.Errorf("msg = %q, want %q", got, tc.msg)
			}
		})
	}
}

func TestScenesScreen_DynamicBadge(t *testing.T) {
	m := testScenesModel()
	view := m.View()
	if !strings.Contains(view, "Energize") || !strings.Contains(view, "◉") {
		t.Errorf("expected dynamic badge on Energize row")
	}
	relaxLine := ""
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "Relax") {
			relaxLine = line
		}
	}
	if strings.Contains(relaxLine, "◉") {
		t.Errorf("static scene must not carry the badge: %q", relaxLine)
	}
}
