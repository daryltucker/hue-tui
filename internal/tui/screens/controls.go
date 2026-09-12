package screens

import (
	"fmt"

	"github.com/angristan/hue-tui/internal/models"
	"github.com/angristan/hue-tui/internal/tui/messages"
	"github.com/angristan/hue-tui/internal/tui/styles"
	tea "github.com/charmbracelet/bubbletea"
)

// ControlsModel is the read-only controls modal: tap switches with per-button
// last events and bindings. No writes, no forms — browse only.
type ControlsModel struct {
	controls []*models.ControlDevice
	selected int

	// Flat list for navigation
	flatList []controlItem

	// Window size
	width  int
	height int
}

type controlItem struct {
	device   *models.ControlDevice
	button   *models.ControlButton
	isHeader bool
}

// NewControlsModel creates a new controls screen model
func NewControlsModel() ControlsModel {
	return ControlsModel{}
}

// SetSize sets the terminal size
func (m *ControlsModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetControls sets the control data
func (m *ControlsModel) SetControls(controls []*models.ControlDevice) {
	m.controls = controls
	m.rebuildFlatList()
}

// rebuildFlatList rebuilds the flat list (device headers + button rows)
func (m *ControlsModel) rebuildFlatList() {
	m.flatList = nil
	for _, dev := range m.controls {
		m.flatList = append(m.flatList, controlItem{device: dev, isHeader: true})
		for i := range dev.Buttons {
			m.flatList = append(m.flatList, controlItem{device: dev, button: &dev.Buttons[i]})
		}
	}

	// Reset selection to the first button (not header)
	m.selected = 0
	for i, item := range m.flatList {
		if !item.isHeader {
			m.selected = i
			break
		}
	}
}

// Update handles messages (browse-only: no activation, no edits)
func (m ControlsModel) Update(msg tea.Msg) (ControlsModel, tea.Cmd) {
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
			if idx := modalRowAtY(m.View(), "Controls", len(m.flatList), msg.Y); idx >= 0 && !m.flatList[idx].isHeader {
				m.selected = idx
			}
			return m, nil
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "C", "q":
			return m, func() tea.Msg { return messages.HideControlsMsg{} }

		case "up", "k":
			m.movePrev()

		case "down", "j":
			m.moveNext()
		}
	}

	return m, nil
}

func (m *ControlsModel) moveNext() {
	for i := m.selected + 1; i < len(m.flatList); i++ {
		if !m.flatList[i].isHeader {
			m.selected = i
			return
		}
	}
}

func (m *ControlsModel) movePrev() {
	for i := m.selected - 1; i >= 0; i-- {
		if !m.flatList[i].isHeader {
			m.selected = i
			return
		}
	}
}

// View renders the controls modal via shared chrome (see modalchrome.go).
func (m ControlsModel) View() string {
	var rows []string
	for i, item := range m.flatList {
		if item.isHeader {
			rows = append(rows, styles.StyleRoomTitle.Render(item.device.Name))
			continue
		}

		nameStyle := styles.StyleSceneItem
		detailStyle := styles.StyleTextMuted
		cursor := "  "
		if i == m.selected {
			nameStyle = styles.StyleSceneItemSelected
			detailStyle = styleAutomationDetailSelected
			cursor = "> "
		}

		btn := item.button
		line := nameStyle.Render(buttonLabel(btn)) + "  " +
			detailStyle.Render(buttonDetail(btn))
		rows = append(rows, cursor+line)
	}

	return modalChrome(m.width, m.height, "Controls", "No controls found",
		"↑/↓ navigate • esc close", rows, nil)
}

// buttonLabel renders "2: scene_cycle".
func buttonLabel(btn *models.ControlButton) string {
	return fmt.Sprintf("%d: %s", btn.Index, btn.Binding)
}

// buttonDetail renders state: "short_release 3d", "—" when never pressed.
func buttonDetail(btn *models.ControlButton) string {
	if btn.LastEvent == "" {
		return "—"
	}
	if btn.Age != "" {
		return btn.LastEvent + " " + btn.Age
	}
	return btn.LastEvent
}
