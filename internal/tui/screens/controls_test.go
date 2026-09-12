package screens

import (
	"testing"

	"github.com/angristan/hue-tui/internal/models"
	"github.com/angristan/hue-tui/internal/tui/messages"
	tea "github.com/charmbracelet/bubbletea"
)

func testControlsModel() ControlsModel {
	m := NewControlsModel()
	m.SetSize(120, 40)
	m.SetControls([]*models.ControlDevice{
		{ID: "d1", Name: "Tap", Buttons: []models.ControlButton{
			{Index: 1, Binding: "all_off", LastEvent: "short_release", Age: "2h"},
			{Index: 2, Binding: "scene_cycle", LastEvent: "", Age: ""},
		}},
		{ID: "d2", Name: "Tap 2", Buttons: []models.ControlButton{
			{Index: 1, Binding: "—", LastEvent: "", Age: ""},
		}},
	})
	return m
}

func TestControlsScreen_Keys(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		msg  string
	}{
		{"down moves past header to button", []string{"down"}, ""},
		{"esc closes", []string{"esc"}, "hide"},
		{"C closes", []string{"C"}, "hide"},
		{"q closes", []string{"q"}, "hide"},
		{"enter does nothing", []string{"enter"}, ""},
		{"space does nothing", []string{" "}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := testControlsModel()
			var cmd tea.Cmd
			for _, k := range tc.keys {
				var updated ControlsModel
				updated, cmd = m.Update(pressKey(k))
				m = updated
			}
			if got := msgType(cmd); got != tc.msg {
				t.Errorf("msg = %q, want %q", got, tc.msg)
			}
		})
	}
	// "hide" is shared with the automations modal type switch coverage above;
	// assert the concrete type once here.
	m := testControlsModel()
	_, cmd := m.Update(pressKey("esc"))
	if _, ok := cmd().(messages.HideControlsMsg); !ok {
		t.Errorf("expected HideControlsMsg, got %T", cmd())
	}
}

func TestControlsScreen_ButtonText(t *testing.T) {
	if got := buttonLabel(&models.ControlButton{Index: 2, Binding: "scene_cycle"}); got != "2: scene_cycle" {
		t.Errorf("label = %q", got)
	}
	cases := []struct {
		btn  models.ControlButton
		want string
	}{
		{models.ControlButton{LastEvent: "short_release", Age: "3d"}, "short_release 3d"},
		{models.ControlButton{LastEvent: "initial_press", Age: ""}, "initial_press"},
		{models.ControlButton{}, "—"},
	}
	for _, tc := range cases {
		if got := buttonDetail(&tc.btn); got != tc.want {
			t.Errorf("detail = %q, want %q", got, tc.want)
		}
	}
}
