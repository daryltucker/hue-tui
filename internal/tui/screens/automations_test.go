package screens

import (
	"encoding/json"
	"testing"

	"github.com/angristan/hue-tui/internal/models"
	"github.com/angristan/hue-tui/internal/tui/messages"
	tea "github.com/charmbracelet/bubbletea"
)

func testAutomationsModel() AutomationsModel {
	m := NewAutomationsModel()
	m.SetSize(120, 40)
	m.SetAutomations([]*models.Automation{
		{ID: "a1", Name: "Weekday", Kind: "Wake-up", RoomID: "r1", Enabled: true, Schedule: "06:00 Weekdays",
			Config: json.RawMessage(`{"fade_in_duration":{"seconds":1800},"when":{"recurrence_days":["monday","tuesday","wednesday","thursday","friday"],"time_point":{"time":{"hour":6,"minute":0},"type":"time"}},"where":[]}`)},
		{ID: "a2", Name: "Tap", Kind: "Switch", RoomID: "r1", Enabled: false,
			Config: json.RawMessage(`{"buttons":{"b1":{}}}`)},
	}, []*models.Room{{ID: "r1", Name: "Bedroom"}})
	return m
}

func pressKey(s string) tea.Msg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// List/edit dispatch is covered by TestAutomationsScreen_ListKeys and
// TestAutomationsScreen_EditKeysTable below; commit/create/delete flows keep
// narrative tests (message contents read better as stories).

func TestAutomationsScreen_EditCommit(t *testing.T) {
	m := testAutomationsModel()
	updated, _ := m.Update(pressKey("e"))
	m = updated
	// Type a new time over the seeded value via backspaces + typing.
	for range "06:00" {
		updated, _ = m.Update(pressKey("backspace"))
		m = updated
	}
	for _, k := range []string{"0", "7", ":", "1", "5"} {
		updated, _ = m.Update(pressKey(k))
		m = updated
	}
	updated, cmd := m.Update(pressKey("enter"))
	_ = updated
	if cmd == nil {
		t.Fatalf("expected commit command, got nil")
	}
	msg, ok := cmd().(messages.EditAutomationMsg)
	if !ok {
		t.Fatalf("expected EditAutomationMsg, got %T", cmd())
	}
	if msg.AutomationID != "a1" || !msg.Edit.HasTime || msg.Edit.Hour != 7 || msg.Edit.Minute != 15 {
		t.Errorf("unexpected commit: %+v", msg)
	}
}

func TestAutomationsScreen_EditCommitValidation(t *testing.T) {
	m := testAutomationsModel()
	updated, _ := m.Update(pressKey("e"))
	m = updated
	// Clear the time and type an out-of-range one; commit must stay with error.
	for range "06:00" {
		updated, _ = m.Update(pressKey("backspace"))
		m = updated
	}
	for _, k := range []string{"9", "9", ":", "9", "9"} {
		updated, _ = m.Update(pressKey(k))
		m = updated
	}
	updated, cmd := m.Update(pressKey("enter"))
	m = updated
	if !m.editing || cmd != nil || m.editErr == "" {
		t.Errorf("expected validation error state, editing=%v err=%q", m.editing, m.editErr)
	}
}

func TestAutomationsScreen_CreateFlow(t *testing.T) {
	m := testAutomationsModel()
	updated, cmd := m.Update(pressKey("a"))
	m = updated
	if cmd != nil {
		t.Errorf("opening create must not emit a command, got %T", cmd())
	}
	if !m.creating {
		t.Fatalf("expected create mode after '+'")
	}
	if m.createRoomID != "r1" || m.editTime != "07:00" {
		t.Errorf("unexpected create defaults: room=%q time=%q", m.createRoomID, m.editTime)
	}
	for _, k := range []string{"T", "a", "p", "e"} {
		updated, _ = m.Update(pressKey(k))
		m = updated
	}
	updated, cmd = m.Update(pressKey("enter"))
	_ = updated
	if cmd == nil {
		t.Fatalf("expected create command, got nil")
	}
	msg, ok := cmd().(messages.AddAutomationMsg)
	if !ok {
		t.Fatalf("expected AddAutomationMsg, got %T", cmd())
	}
	if msg.Name != "Tape" || msg.RoomID != "r1" || msg.Hour != 7 || len(msg.Days) != 5 {
		t.Errorf("unexpected create request: %+v", msg)
	}
}

func TestAutomationsScreen_CreateRequiresName(t *testing.T) {
	m := testAutomationsModel()
	updated, _ := m.Update(pressKey("a"))
	m = updated
	updated, cmd := m.Update(pressKey("enter"))
	m = updated
	if !m.creating || cmd != nil || m.editErr == "" {
		t.Errorf("expected name-required error state")
	}
}

func TestAutomationsScreen_DeleteConfirm(t *testing.T) {
	m := testAutomationsModel()
	updated, cmd := m.Update(pressKey("d"))
	m = updated
	if cmd != nil {
		t.Errorf("arming delete must not emit a command, got %T", cmd())
	}
	if !m.confirming {
		t.Fatalf("expected confirm state after 'D'")
	}
	// "n" keeps, modal stays open.
	updated, cmd = m.Update(pressKey("n"))
	m = updated
	if m.confirming || cmd != nil {
		t.Errorf("expected clean cancel")
	}
	// "y" deletes the selected automation (a1).
	updated, _ = m.Update(pressKey("d"))
	m = updated
	updated, cmd = m.Update(pressKey("y"))
	_ = updated
	if cmd == nil {
		t.Fatalf("expected delete command, got nil")
	}
	msg, ok := cmd().(messages.DeleteAutomationMsg)
	if !ok || msg.AutomationID != "a1" {
		t.Errorf("unexpected delete request: %+v", cmd())
	}
}

// modeOf names the modal state for table assertions.
func modeOf(m AutomationsModel) string {
	switch {
	case m.creating:
		return "creating"
	case m.editing:
		return "editing"
	case m.confirming:
		return "confirming"
	default:
		return ""
	}
}

// msgType names the emitted message ("": none). Constructors only — safe to call.
func msgType(cmd tea.Cmd) string {
	if cmd == nil {
		return ""
	}
	switch cmd().(type) {
	case messages.ToggleAutomationMsg:
		return "toggle"
	case messages.HideAutomationsMsg, messages.HideControlsMsg:
		return "hide"
	case messages.EditAutomationMsg:
		return "edit"
	case messages.AddAutomationMsg:
		return "add"
	case messages.DeleteAutomationMsg:
		return "delete"
	default:
		return "other"
	}
}

// runKeys presses a sequence from a fresh modal, returning the final state.
func runKeys(keys ...string) (AutomationsModel, tea.Cmd) {
	m := testAutomationsModel()
	var cmd tea.Cmd
	for _, k := range keys {
		var updated AutomationsModel
		updated, cmd = m.Update(pressKey(k))
		m = updated
	}
	return m, cmd
}

func TestAutomationsScreen_ListKeys(t *testing.T) {
	tests := []struct {
		name  string
		keys  []string
		mode  string
		msg   string
		msgID string
	}{
		{"space toggles selection", []string{" "}, "", "toggle", "a1"},
		{"esc closes", []string{"esc"}, "", "hide", ""},
		{"t closes", []string{"t"}, "", "hide", ""},
		{"q closes", []string{"q"}, "", "hide", ""},
		{"enter does nothing", []string{"enter"}, "", "", ""},
		{"e opens edit", []string{"e"}, "editing", "", ""},
		{"e ignores switch binding", []string{"j", "e"}, "", "", ""},
		{"a opens create", []string{"a"}, "creating", "", ""},
		{"d arms delete confirm", []string{"d"}, "confirming", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, cmd := runKeys(tc.keys...)
			if modeOf(m) != tc.mode {
				t.Errorf("mode = %q, want %q", modeOf(m), tc.mode)
			}
			if got := msgType(cmd); got != tc.msg {
				t.Errorf("msg = %q, want %q", got, tc.msg)
			}
			if tc.msgID != "" {
				tm, _ := cmd().(messages.ToggleAutomationMsg)
				if tm.AutomationID != tc.msgID {
					t.Errorf("toggle id = %q, want %q", tm.AutomationID, tc.msgID)
				}
			}
		})
	}
}

func TestAutomationsScreen_EditKeysTable(t *testing.T) {
	weekdays := [7]bool{true, true, true, true, true, false, false}
	weekends := [7]bool{false, false, false, false, false, true, true}
	tests := []struct {
		name   string
		keys   []string
		verify func(t *testing.T, m AutomationsModel)
	}{
		{"tab cycles to days", []string{"e", "tab"},
			func(t *testing.T, m AutomationsModel) {
				if m.editField != 1 {
					t.Errorf("field = %d, want 1", m.editField)
				}
			}},
		{"1 toggles Monday", []string{"e", "tab", "1"},
			func(t *testing.T, m AutomationsModel) {
				if m.editDays[0] {
					t.Errorf("Monday should be off")
				}
			}},
		{"cursor and space flip Tuesday", []string{"e", "tab", "right", " "},
			func(t *testing.T, m AutomationsModel) {
				if m.editDays[1] {
					t.Errorf("Tuesday should be off")
				}
			}},
		{"p cycles to weekends", []string{"e", "tab", "p"},
			func(t *testing.T, m AutomationsModel) {
				if m.editDays != weekends {
					t.Errorf("want weekends, got %v", m.editDays)
				}
			}},
		{"seeds carry bridge values", []string{"e"},
			func(t *testing.T, m AutomationsModel) {
				if m.editTime != "06:00" || m.editFade != "30m" || m.editDays != weekdays {
					t.Errorf("bad seeds: %q %q %v", m.editTime, m.editFade, m.editDays)
				}
			}},
		{"up nudges time", []string{"e", "up"},
			func(t *testing.T, m AutomationsModel) {
				if m.editTime != "06:15" {
					t.Errorf("time = %q, want 06:15", m.editTime)
				}
			}},
		{"nudge wraps midnight", []string{"e", "backspace", "backspace", "backspace", "backspace", "backspace", "2", "3", ":", "5", "0", "up"},
			func(t *testing.T, m AutomationsModel) {
				if m.editTime != "00:05" {
					t.Errorf("time = %q, want 00:05", m.editTime)
				}
			}},
		{"fade presets step", []string{"e", "tab", "tab", "up"},
			func(t *testing.T, m AutomationsModel) {
				if m.editFade != "45m" {
					t.Errorf("fade = %q, want 45m", m.editFade)
				}
			}},
		{"name takes every key", []string{"a", "K", "j", "k", " ", "7"},
			func(t *testing.T, m AutomationsModel) {
				if m.createName != "Kjk 7" {
					t.Errorf("name = %q, want Kjk 7", m.createName)
				}
			}},
		{"esc cancels clean", []string{"e", "esc"},
			func(t *testing.T, m AutomationsModel) {
				if modeOf(m) != "" {
					t.Errorf("mode = %q, want closed", modeOf(m))
				}
			}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := runKeys(tc.keys...)
			tc.verify(t, m)
		})
	}
}
