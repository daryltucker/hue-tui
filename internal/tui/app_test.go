package tui

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/angristan/hue-tui/internal/config"
	"github.com/angristan/hue-tui/internal/tui/messages"
)

func TestDemoModeInit(t *testing.T) {
	// Create a demo mode model
	cfg := &config.Config{}
	model := NewModel(cfg, true)

	t.Logf("Initial state: screen=%d, demoMode=%v, bridge=%v", model.screen, model.demoMode, model.bridge != nil)

	if model.screen != ScreenMain {
		t.Errorf("Expected ScreenMain, got %d", model.screen)
	}
	if !model.demoMode {
		t.Error("Expected demoMode to be true")
	}
	if model.bridge == nil {
		t.Fatal("Expected bridge to be set")
	}

	// Simulate the fetchDataCmd directly
	fetchCmd := model.fetchDataCmd()
	fetchMsg := fetchCmd()
	t.Logf("fetchDataCmd returned: %T", fetchMsg)

	if dataMsg, ok := fetchMsg.(messages.DataFetchedMsg); ok {
		t.Logf("DataFetchedMsg: %d rooms, %d scenes", len(dataMsg.Rooms), len(dataMsg.Scenes))

		if len(dataMsg.Rooms) == 0 {
			t.Fatal("DataFetchedMsg.Rooms is empty!")
		}
		if len(dataMsg.Scenes) == 0 {
			t.Fatal("DataFetchedMsg.Scenes is empty!")
		}

		// Now send this message to Update
		newModel, _ := model.Update(dataMsg)
		updatedModel := newModel.(Model)

		// Check via View output - it should show "Connected" not "Loading"
		view := updatedModel.View()
		t.Logf("View output (first 200 chars): %s", view[:min(200, len(view))])

		if contains(view, "Loading") {
			t.Error("View should not contain 'Loading' after DataFetchedMsg")
		}
		if !contains(view, "Connected") {
			t.Error("View should contain 'Connected' after DataFetchedMsg")
		}
	} else if errMsg, ok := fetchMsg.(messages.ErrorMsg); ok {
		t.Fatalf("fetchDataCmd returned error: %v", errMsg.Err)
	} else {
		t.Fatalf("fetchDataCmd returned unexpected type: %T", fetchMsg)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// TestUserActionClearsErrorBanner locks Finding 1's fix (2026-12-08):
// user input (key or mouse) acknowledges the standing error banner; a new
// ErrorMsg re-sets it. Before the fix m.err had NO clear path at all -
// once a bridge error landed it stuck until quit, so a new failure was
// indistinguishable from a stale one (operator live-bridge test).
func TestUserActionClearsErrorBanner(t *testing.T) {
	cfg := &config.Config{}
	model := NewModel(cfg, true)

	newModel, _ := model.Update(messages.ErrorMsg{Err: errors.New("boom")})
	m := newModel.(Model)
	if m.err == nil {
		t.Fatal("expected m.err set after ErrorMsg")
	}

	// A keypress acknowledges the standing error.
	newModel, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m = newModel.(Model)
	if m.err != nil {
		t.Errorf("expected m.err cleared after keypress, got %v", m.err)
	}

	// A mouse event is user input too - same acknowledgment.
	newModel, _ = m.Update(messages.ErrorMsg{Err: errors.New("boom2")})
	m = newModel.(Model)
	newModel, _ = m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	m = newModel.(Model)
	if m.err != nil {
		t.Errorf("expected m.err cleared after mouse event, got %v", m.err)
	}

	// The banner must still be able to RE-SET: an ErrorMsg arriving after a
	// clear (e.g. the async result of the very action that cleared it) shows
	// again. This is the "reflects the LAST action" contract.
	newModel, _ = m.Update(messages.ErrorMsg{Err: errors.New("boom3")})
	m = newModel.(Model)
	if m.err == nil {
		t.Error("expected m.err re-set by a fresh ErrorMsg after clearing")
	}
}
