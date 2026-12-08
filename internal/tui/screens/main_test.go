package screens

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/angristan/hue-tui/internal/models"
	"github.com/angristan/hue-tui/internal/tui/messages"
)

// Regression test: panel list rows must share identical indentation.
// LipGloss pads the empty line after a styled trailing newline, so rendering
// "Header:\n" inside a single Render() call indents the following row by the
// header's width. Headers must be rendered without trailing newlines.
func TestRoomPanel_LightRowsAligned(t *testing.T) {
	room := &models.Room{
		ID:             "room-bedroom",
		Name:           "Bedroom",
		GroupedLightID: "group-bedroom",
		Lights: []*models.Light{
			{ID: "light-1", Name: "Bedside Left", On: true, Brightness: 76},
			{ID: "2", Name: "Bedside Right", On: false},
			{ID: "3", Name: "Ceiling Light", On: false},
		},
	}
	room.UpdateState()

	m := NewMainModel(nil)
	m.SetSize(120, 40)
	m.SetData([]*models.Room{room}, nil)
	lines := strings.Split(m.renderRoomPanel(40), "\n")

	var indents []int
	inLights := false
	for _, line := range lines {
		if strings.Contains(line, "Lights:") {
			inLights = true
			continue
		}
		if !inLights {
			continue
		}
		inner := strings.TrimSuffix(strings.TrimPrefix(line, "│"), "│")
		if strings.TrimSpace(inner) == "" {
			continue
		}
		if strings.Contains(inner, "Automations:") || strings.Contains(inner, "space toggle") {
			break
		}
		indents = append(indents, len(inner)-len(strings.TrimLeft(inner, " ")))
	}

	if len(indents) != 3 {
		t.Fatalf("expected 3 light rows, got %d", len(indents))
	}
	for _, n := range indents[1:] {
		if n != indents[0] {
			t.Fatalf("misaligned light rows: leading spaces %v", indents)
		}
	}
}

func TestMainList_ZoneSection(t *testing.T) {
	lamp := &models.Light{ID: "1", Name: "Lamp", On: true, Brightness: 100}
	room := &models.Room{ID: "r1", Name: "Bedroom", Lights: []*models.Light{lamp}}
	zone := &models.Room{ID: "z1", Name: "Downstairs", Kind: "zone", Lights: []*models.Light{lamp}}
	room.UpdateState()
	zone.UpdateState()

	m := NewMainModel(nil)
	m.SetSize(120, 40)
	m.SetData([]*models.Room{room}, nil)
	m.SetZones([]*models.Room{zone})
	view := m.View()

	bedroomAt := strings.Index(view, "Bedroom")
	zoneAt := strings.Index(view, "◇ Downstairs")
	if bedroomAt < 0 || zoneAt < 0 {
		t.Fatalf("expected room and marked zone section")
	}
	if zoneAt < bedroomAt {
		t.Errorf("zones must render after rooms")
	}
	// Empty zones vanish without a trace.
	m.SetZones(nil)
	if strings.Contains(m.View(), "◇") {
		t.Errorf("empty zones must not render")
	}
}

// TestRenderHelpRoomKeys locks Finding 3's hint fix (2026-12-08): the help
// bar must name what each room key does (a=on, x=off) instead of the
// ambiguous "a/x room" hint that left the operator guessing.
func TestRenderHelpRoomKeys(t *testing.T) {
	m := NewMainModel(nil)
	m.SetSize(200, 40) // full tier (>= 90 cols)
	help := m.renderHelp()
	if strings.Contains(help, "a/x") {
		t.Errorf("ambiguous a/x hint should be gone, got: %q", help)
	}
	if !strings.Contains(help, "room on") || !strings.Contains(help, "room off") {
		t.Errorf("help should name both room keys explicitly, got: %q", help)
	}
}

// TestRoomKeysExplainNoOp locks Finding 3's guard fix: a/x outside a room
// with a bridge group must explain itself through the error channel instead
// of silently doing nothing (the guard had no else branch).
func TestRoomKeysExplainNoOp(t *testing.T) {
	// Case 1: a room IS selected but has no grouped_light service.
	room := &models.Room{ID: "r1", Name: "Lonely", Lights: []*models.Light{{ID: "l1", Name: "Lamp"}}}
	room.UpdateState()
	m := NewMainModel(nil)
	m.SetSize(70, 30)
	m.SetData([]*models.Room{room}, nil)
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")}, nil, nil)
	_ = updated
	if cmd == nil {
		t.Fatal("room without group: expected a feedback cmd, got nil (silent no-op)")
	}
	msg := cmd()
	em, ok := msg.(messages.ErrorMsg)
	if !ok {
		t.Fatalf("room without group: feedback cmd returned %T, want messages.ErrorMsg", msg)
	}
	if !strings.Contains(em.Err.Error(), "grouped_light") {
		t.Errorf("room without group: feedback should name the missing service, got %q", em.Err.Error())
	}

	// Case 2: nothing selected at all (empty model).
	m2 := NewMainModel(nil)
	m2.SetSize(70, 30)
	_, cmd2 := m2.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")}, nil, nil)
	if cmd2 == nil {
		t.Fatal("no selection: expected a feedback cmd, got nil (silent no-op)")
	}
	msg2 := cmd2()
	em2, ok2 := msg2.(messages.ErrorMsg)
	if !ok2 {
		t.Fatalf("no selection: feedback cmd returned %T, want messages.ErrorMsg", msg2)
	}
	if !strings.Contains(em2.Err.Error(), "no room selected") {
		t.Errorf("no selection: unexpected message %q", em2.Err.Error())
	}
}
