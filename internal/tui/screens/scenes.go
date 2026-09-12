package screens

import (
	"github.com/angristan/hue-tui/internal/models"
	"github.com/angristan/hue-tui/internal/tui/messages"
	"github.com/angristan/hue-tui/internal/tui/styles"
	tea "github.com/charmbracelet/bubbletea"
)

// ScenesModel is the scenes modal model
type ScenesModel struct {
	scenes   []*models.Scene
	rooms    []*models.Room
	selected int

	// Grouped scenes by room
	groupedScenes map[string][]*models.Scene
	roomOrder     []string

	// Flat list for navigation
	flatList []sceneItem

	// Filter to a specific room (empty = show all)
	filterRoomID   string
	filterRoomName string

	// Window size
	width  int
	height int
}

type sceneItem struct {
	scene    *models.Scene
	isHeader bool
	roomName string
}

// NewScenesModel creates a new scenes screen model
func NewScenesModel() ScenesModel {
	return ScenesModel{}
}

// SetSize sets the terminal size
func (m *ScenesModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetScenes sets the scene data
func (m *ScenesModel) SetScenes(scenes []*models.Scene, rooms []*models.Room) {
	m.scenes = scenes
	m.rooms = rooms
	m.groupedScenes = models.ScenesByRoom(scenes)
	m.rebuildFlatList()
}

// SetRoomFilter sets the room filter and rebuilds the list
func (m *ScenesModel) SetRoomFilter(roomID string) {
	m.filterRoomID = roomID
	m.filterRoomName = ""

	// Find room name for the filter
	if roomID != "" {
		for _, room := range m.rooms {
			if room.ID == roomID {
				m.filterRoomName = room.Name
				break
			}
		}
	}

	m.rebuildFlatList()
}

// rebuildFlatList rebuilds the flat list based on current filter
func (m *ScenesModel) rebuildFlatList() {
	// Build room order and flat list
	m.roomOrder = nil
	m.flatList = nil

	for _, room := range m.rooms {
		// Skip if filtering to a specific room and this isn't it
		if m.filterRoomID != "" && room.ID != m.filterRoomID {
			continue
		}

		if scenes, ok := m.groupedScenes[room.ID]; ok && len(scenes) > 0 {
			m.roomOrder = append(m.roomOrder, room.ID)

			// Only add room header if showing all rooms (no filter)
			if m.filterRoomID == "" {
				m.flatList = append(m.flatList, sceneItem{
					isHeader: true,
					roomName: room.Name,
				})
			}

			// Add scenes
			for _, scene := range scenes {
				m.flatList = append(m.flatList, sceneItem{
					scene:    scene,
					roomName: room.Name,
				})
			}
		}
	}

	// Reset selection
	m.selected = 0
	// Skip to first scene (not header)
	for i, item := range m.flatList {
		if !item.isHeader {
			m.selected = i
			break
		}
	}
}

// Update handles messages
func (m ScenesModel) Update(msg tea.Msg) (ScenesModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.MouseMsg:
		if isWheelEvent(msg) {
			switch msg.Button {
			case tea.MouseButtonWheelUp:
				m.movePrev()
			case tea.MouseButtonWheelDown:
				m.moveNext()
			}
			return m, nil
		}
		if msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionPress {
			if idx := modalRowAtY(m.View(), "Scenes", len(m.flatList), msg.Y); idx >= 0 && !m.flatList[idx].isHeader {
				m.selected = idx
			}
			return m, nil
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "s", "q":
			return m, func() tea.Msg { return messages.HideScenesMsg{} }

		case "up", "k":
			m.movePrev()

		case "down", "j":
			m.moveNext()

		case "enter":
			if m.selected >= 0 && m.selected < len(m.flatList) {
				item := m.flatList[m.selected]
				if !item.isHeader && item.scene != nil {
					return m, func() tea.Msg {
						return messages.SceneActivatedMsg{SceneID: item.scene.ID}
					}
				}
			}

		case "d":
			if m.selected >= 0 && m.selected < len(m.flatList) {
				item := m.flatList[m.selected]
				if !item.isHeader && item.scene != nil {
					return m, func() tea.Msg {
						return messages.SceneDynamicMsg{SceneID: item.scene.ID}
					}
				}
			}
		}
	}

	return m, nil
}

func (m *ScenesModel) moveNext() {
	for i := m.selected + 1; i < len(m.flatList); i++ {
		if !m.flatList[i].isHeader {
			m.selected = i
			return
		}
	}
}

func (m *ScenesModel) movePrev() {
	for i := m.selected - 1; i >= 0; i-- {
		if !m.flatList[i].isHeader {
			m.selected = i
			return
		}
	}
}

// View renders the scenes modal via shared chrome (see modalchrome.go).
func (m ScenesModel) View() string {
	title := "Scenes"
	if m.filterRoomName != "" {
		title = m.filterRoomName + " Scenes"
	}
	var rows []string
	for i, item := range m.flatList {
		if item.isHeader {
			rows = append(rows, styles.StyleRoomTitle.Render(item.roomName))
			continue
		}

		style := styles.StyleSceneItem
		cursor := "  "
		if i == m.selected {
			style = styles.StyleSceneItemSelected
			cursor = "> "
		}

		name := item.scene.Name
		if item.scene.IsDynamic {
			name += " ◉"
		}
		rows = append(rows, cursor+style.Render(name))
	}

	return modalChrome(m.width, m.height, title, "No scenes available",
		"↑/↓ navigate • enter run • d animate • esc", rows, nil)
}
