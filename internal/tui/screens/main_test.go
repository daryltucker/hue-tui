package screens

import (
	"strings"
	"testing"

	"github.com/angristan/hue-tui/internal/models"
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
