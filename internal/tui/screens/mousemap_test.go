package screens

import (
	"strings"
	"testing"

	"github.com/angristan/hue-tui/internal/models"
	tea "github.com/charmbracelet/bubbletea"
)

func TestContentRowToItem(t *testing.T) {
	room := &models.Room{ID: "r1", Name: "R"}
	l1 := &models.Light{ID: "1", Name: "A"}
	l2 := &models.Light{ID: "2", Name: "B"}
	items := []listItem{
		{isRoom: true, room: room}, // line 0
		{isRoom: false, light: l1}, // line 1
		{isRoom: true, room: room}, // blank 2, header 3
		{isRoom: false, light: l2}, // line 4
	}
	cases := []struct {
		y, scroll, want int
	}{
		{0, 0, 0},
		{1, 0, 1},
		{2, 0, -1}, // blank separator
		{3, 0, 2},
		{4, 0, 3},
		{5, 0, -1}, // past end
		{0, 2, -1}, // scroll indicator
		{1, 2, 2},  // first visible has no separator
		{2, 2, 3},
	}
	for _, tc := range cases {
		if got := contentRowToItem(items, tc.scroll, tc.y); got != tc.want {
			t.Errorf("contentRowToItem(y=%d, scroll=%d) = %d, want %d", tc.y, tc.scroll, got, tc.want)
		}
	}
}

func TestContentStartY(t *testing.T) {
	// Header(0), search-or-blank(1), [search? blank(2)]: content follows.
	// Locked by TestMainListAgainstRender (items found at Y 2 unsearched).
	if contentStartY(false) != 2 || contentStartY(true) != 3 {
		t.Errorf("content start wrong")
	}
}

// modalRenderCase bundles one rendered modal with its row count and the
// in-order content markers identifying each row (headers included).
type modalRenderCase struct {
	name     string
	rendered string
	rows     int
	markers  []string
}

// TestModalRowAtY walks real renders: every row line must map to itself,
// chrome/blank/help/form lines must miss. Sizes include odd and narrow.
func TestModalRowAtY(t *testing.T) {
	auto := NewAutomationsModel()
	auto.SetSize(120, 40)
	auto.SetAutomations([]*models.Automation{
		{ID: "a1", Name: "One", RoomID: "r1"},
		{ID: "a2", Name: "Two", RoomID: "r1"},
	}, []*models.Room{{ID: "r1", Name: "R"}})

	sc := NewScenesModel()
	sc.SetSize(100, 30)
	sc.SetScenes([]*models.Scene{
		{ID: "s1", Name: "Relax", RoomID: "r1"},
	}, []*models.Room{{ID: "r1", Name: "R"}})

	ctl := NewControlsModel()
	ctl.SetSize(90, 25)
	ctl.SetControls([]*models.ControlDevice{
		{ID: "d1", Name: "Tap", Buttons: []models.ControlButton{
			{Index: 1, Binding: "all_off", LastEvent: "short_release", Age: "2h"},
		}},
	})

	narrow := NewAutomationsModel()
	narrow.SetSize(70, 20)
	narrow.SetAutomations([]*models.Automation{
		{ID: "a1", Name: "One", RoomID: "r1"},
	}, []*models.Room{{ID: "r1", Name: "R"}})

	cases := []modalRenderCase{
		{"automations", auto.View(), 3, []string{"R", "One", "Two"}}, // header + 2 rows
		{"scenes", sc.View(), 2, []string{"R", "Relax"}},             // header + 1 row
		{"controls", ctl.View(), 2, []string{"Tap", "1:"}},           // header + 1 row
		{"narrow", narrow.View(), 2, []string{"R", "One"}},           // wrapping likely: must hold anyway
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lines := strings.Split(tc.rendered, "\n")
			// Every marker must map to its index, in render order.
			from := 0
			for i, marker := range tc.markers {
				found := -1
				for y := from; y < len(lines); y++ {
					if strings.Contains(lines[y], marker) {
						found = y
						from = y + 1
						break
					}
				}
				if found < 0 {
					t.Fatalf("marker %q not found", marker)
				}
				if got := modalRowAtY(tc.rendered, modalTitleOf(tc.name), tc.rows, found); got != i {
					t.Errorf("marker %q at Y %d: mapped to %d, want %d", marker, found, got, i)
				}
			}
			// Borders and far edges must miss.
			for _, y := range []int{0, len(lines) - 1} {
				if got := modalRowAtY(tc.rendered, modalTitleOf(tc.name), tc.rows, y); got != -1 {
					t.Errorf("chrome Y %d mapped to %d, want -1", y, got)
				}
			}
		})
	}
}

// TestModalRowAtYEditForm ensures form/confirm lines below the list never map.
func TestModalRowAtYEditForm(t *testing.T) {
	auto := NewAutomationsModel()
	auto.SetSize(120, 40)
	auto.SetAutomations([]*models.Automation{
		{ID: "a1", Name: "One", RoomID: "r1"},
	}, []*models.Room{{ID: "r1", Name: "R"}})
	// Open the edit form: every line below the rows must miss.
	auto.SetRoomFilter("r1") // single row, no header: form lines must all miss
	auto.editing = true
	auto.editID = "a1"
	auto.editTitle = "One"
	rendered := auto.View()
	lines := strings.Split(rendered, "\n")
	mapped := 0
	for y := range lines {
		if idx := modalRowAtY(rendered, "Automations", 1, y); idx >= 0 {
			mapped++
			if idx != 0 {
				t.Errorf("Y %d mapped to %d, want 0 or miss", y, idx)
			}
		}
	}
	if mapped != 1 {
		t.Errorf("expected exactly the 1 row mapped, got %d hits", mapped)
	}
}

// TestMainListAgainstRender locks contentRowToItem + contentStartY to a real
// main-list render: every item row must map back to its index.
func TestMainListAgainstRender(t *testing.T) {
	lamp := &models.Light{ID: "1", Name: "LampA", On: true, Brightness: 100}
	lamp2 := &models.Light{ID: "2", Name: "LampB", On: false}
	room := &models.Room{ID: "r1", Name: "Bedroom", Lights: []*models.Light{lamp, lamp2}}
	room.UpdateState()
	m := NewMainModel(nil)
	m.SetSize(70, 30) // narrow: no side panel
	m.SetData([]*models.Room{room}, nil)
	view := m.View()
	lines := strings.Split(view, "\n")
	base := contentStartY(false)
	if !strings.Contains(lines[0], "HUE CLI") {
		t.Fatalf("header not on line 0")
	}
	for idx, item := range m.items {
		want := ""
		if item.isRoom {
			want = item.room.Name
		} else {
			want = item.light.Name
		}
		found := -1
		for y := base; y < len(lines); y++ {
			if strings.Contains(lines[y], want) {
				found = y
				break
			}
		}
		if found < 0 {
			t.Fatalf("row %q not found in render", want)
		}
		if got := contentRowToItem(m.items, m.scrollOffset, found-base); got != idx {
			t.Errorf("item %d (%q) at Y %d: mapped to %d", idx, want, found, got)
		}
	}
}

func modalTitleOf(caseName string) string {
	switch caseName {
	case "scenes":
		return "Scenes"
	case "controls":
		return "Controls"
	default:
		return "Automations"
	}
}

func clickMsg(x, y int, button tea.MouseButton) tea.Msg {
	return tea.MouseMsg{X: x, Y: y, Button: button, Action: tea.MouseActionPress}
}

func wheelMsg(down bool) tea.Msg {
	button := tea.MouseButtonWheelUp
	if down {
		button = tea.MouseButtonWheelDown
	}
	return tea.MouseMsg{Button: button, Action: tea.MouseActionPress}
}

// TestMainListClicks drives synthetic mouse events at rows located in a real
// render: clicks must select, wheel must move, chrome/panel must not.
func TestMainListClicks(t *testing.T) {
	lamp := &models.Light{ID: "1", Name: "LampA", On: true, Brightness: 100}
	lamp2 := &models.Light{ID: "2", Name: "LampB", On: false}
	room := &models.Room{ID: "r1", Name: "Bedroom", Lights: []*models.Light{lamp, lamp2}}
	room.UpdateState()

	fresh := func() MainModel {
		m := NewMainModel(nil)
		m.SetSize(70, 30) // narrow: no side panel
		m.SetData([]*models.Room{room}, nil)
		return m
	}
	findY := func(t *testing.T, m MainModel, want string) int {
		t.Helper()
		for y, line := range strings.Split(m.View(), "\n") {
			if strings.Contains(line, want) {
				return y
			}
		}
		t.Fatalf("row %q not rendered", want)
		return -1
	}

	m := fresh()
	updated, _ := m.Update(findY(t, m, "LampB"), nil, nil)
	_ = updated
	// Click the LampB row: selection must land on it.
	y := findY(t, m, "LampB")
	updated, _ = m.Update(clickMsg(5, y, tea.MouseButtonLeft), nil, nil)
	m = updated
	if got := m.SelectedLight(); got == nil || got.Name != "LampB" {
		t.Errorf("click selected %+v, want LampB", got)
	}
	// Click the header/status chrome: selection must not move.
	before := m.selectedIndex
	updated, _ = m.Update(clickMsg(5, 0, tea.MouseButtonLeft), nil, nil)
	m = updated
	if m.selectedIndex != before {
		t.Errorf("chrome click moved selection to %d", m.selectedIndex)
	}
	// Wheel up moves one row (selection sits last at index 2).
	updated, _ = m.Update(wheelMsg(false), nil, nil)
	m = updated
	if m.selectedIndex != before-1 {
		t.Errorf("wheel up: index %d, want %d", m.selectedIndex, before-1)
	}
	// Panel clicks (wide layout) select nothing.
	wide := NewMainModel(nil)
	wide.SetSize(120, 30)
	wide.showPanel = true
	wide.SetData([]*models.Room{room}, nil)
	before = wide.selectedIndex
	updatedW, _ := wide.Update(clickMsg(110, 10, tea.MouseButtonLeft), nil, nil)
	wide = updatedW
	if wide.selectedIndex != before {
		t.Errorf("panel click moved selection")
	}
}

// TestModalClicks drives clicks at rendered rows for every modal.
func TestModalClicks(t *testing.T) {
	auto := NewAutomationsModel()
	auto.SetSize(120, 40)
	auto.SetAutomations([]*models.Automation{
		{ID: "a1", Name: "One", RoomID: "r1"},
		{ID: "a2", Name: "Two", RoomID: "r1"},
	}, []*models.Room{{ID: "r1", Name: "R"}})

	findY := func(t *testing.T, view, want string) int {
		t.Helper()
		for y, line := range strings.Split(view, "\n") {
			if strings.Contains(line, want) {
				return y
			}
		}
		t.Fatalf("row %q not rendered", want)
		return -1
	}
	updated, _ := auto.Update(clickMsg(40, findY(t, auto.View(), "Two"), tea.MouseButtonLeft))
	auto = updated
	if auto.selected != 2 {
		t.Errorf("click selected %d, want 2 (header 0 + row 1)", auto.selected)
	}
	// Header click must not move (selection stays).
	updated, _ = auto.Update(clickMsg(40, findY(t, auto.View(), "R"), tea.MouseButtonLeft))
	auto = updated
	if auto.selected != 2 {
		t.Errorf("header click moved selection to %d", auto.selected)
	}
	// Wheel moves within the modal.
	updated, _ = auto.Update(wheelMsg(false))
	auto = updated
	if auto.selected != 1 {
		t.Errorf("wheel up: selected %d, want 1", auto.selected)
	}
}
