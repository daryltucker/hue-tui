package screens

import (
	"testing"

	"github.com/angristan/hue-tui/internal/models"
	"github.com/angristan/hue-tui/internal/tui/messages"
	tea "github.com/charmbracelet/bubbletea"
)

func testAutomationsModel() AutomationsModel {
	m := NewAutomationsModel()
	m.SetSize(120, 40)
	m.SetAutomations([]*models.Automation{
		{ID: "a1", Name: "Weekday", Kind: "Wake-up", RoomID: "r1", Enabled: true, Schedule: "06:00 Weekdays"},
		{ID: "a2", Name: "Water", Kind: "Scene timer", RoomID: "r1", Enabled: false},
	}, []*models.Room{{ID: "r1", Name: "Bedroom"}})
	return m
}

func pressKey(s string) tea.Msg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestAutomationsScreen_ToggleKey(t *testing.T) {
	m := testAutomationsModel()
	// Selection lands on the first automation; space (house toggle key) must
	// request its toggle.
	updated, cmd := m.Update(pressKey(" "))
	_ = updated
	if cmd == nil {
		t.Fatalf("expected a command from 'e', got nil")
	}
	switch msg := cmd().(type) {
	case messages.ToggleAutomationMsg:
		if msg.AutomationID != "a1" {
			t.Errorf("expected toggle for a1, got %s", msg.AutomationID)
		}
	default:
		t.Errorf("expected ToggleAutomationMsg, got %T", msg)
	}
}

func TestAutomationsScreen_CloseKeys(t *testing.T) {
	for _, key := range []string{"esc", "t", "q"} {
		m := testAutomationsModel()
		_, cmd := m.Update(pressKey(key))
		if cmd == nil {
			t.Fatalf("expected a command from %q, got nil", key)
		}
		if _, ok := cmd().(messages.HideAutomationsMsg); !ok {
			t.Errorf("expected HideAutomationsMsg from %q, got %T", key, cmd())
		}
	}
}

func TestAutomationsScreen_EnterIsNoOp(t *testing.T) {
	m := testAutomationsModel()
	_, cmd := m.Update(pressKey("enter"))
	// No "enter" case exists (read-only v1): must produce no command.
	if cmd != nil {
		t.Errorf("expected no command from enter, got %T", cmd())
	}
}
