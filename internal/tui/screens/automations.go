package screens

import (
	"strings"

	"github.com/angristan/hue-tui/internal/models"
	"github.com/angristan/hue-tui/internal/tui/messages"
	"github.com/angristan/hue-tui/internal/tui/styles"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// AutomationsModel is the read-only automations modal model (v1: no writes).
type AutomationsModel struct {
	automations []*models.Automation
	rooms       []*models.Room
	selected    int

	// Grouped automations by room
	groupedAutomations map[string][]*models.Automation
	roomOrder          []string

	// Flat list for navigation
	flatList []automationItem

	// Filter to a specific room (empty = show all)
	filterRoomID   string
	filterRoomName string

	// Window size
	width  int
	height int
}

type automationItem struct {
	automation *models.Automation
	isHeader   bool
	roomName   string
}

// Selected-row detail styles: the stock muted/green-on-default styles wash out
// inside the lavender selection block, so details go inverse and the on/off
// status goes bold-inverse to stay legible.
var (
	styleAutomationDetailSelected = lipgloss.NewStyle().
					Foreground(styles.ColorTextInverse).
					Background(styles.ColorPrimary)
	styleAutomationStatusSelected = lipgloss.NewStyle().
					Foreground(styles.ColorTextInverse).
					Background(styles.ColorPrimary).
					Bold(true)
)

// NewAutomationsModel creates a new automations screen model
func NewAutomationsModel() AutomationsModel {
	return AutomationsModel{}
}

// SetSize sets the terminal size
func (m *AutomationsModel) SetSize(width, height int) {
	m.width = width
	m.height = height
}

// SetAutomations sets the automation data
func (m *AutomationsModel) SetAutomations(automations []*models.Automation, rooms []*models.Room) {
	m.automations = automations
	m.rooms = rooms
	m.groupedAutomations = models.AutomationsByRoom(automations)
	m.rebuildFlatList()
}

// SetRoomFilter sets the room filter and rebuilds the list
func (m *AutomationsModel) SetRoomFilter(roomID string) {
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
func (m *AutomationsModel) rebuildFlatList() {
	// Build room order and flat list
	m.roomOrder = nil
	m.flatList = nil

	for _, room := range m.rooms {
		// Skip if filtering to a specific room and this isn't it
		if m.filterRoomID != "" && room.ID != m.filterRoomID {
			continue
		}

		if automations, ok := m.groupedAutomations[room.ID]; ok && len(automations) > 0 {
			m.roomOrder = append(m.roomOrder, room.ID)

			// Only add room header if showing all rooms (no filter)
			if m.filterRoomID == "" {
				m.flatList = append(m.flatList, automationItem{
					isHeader: true,
					roomName: room.Name,
				})
			}

			// Add automations
			for _, automation := range automations {
				m.flatList = append(m.flatList, automationItem{
					automation: automation,
					roomName:   room.Name,
				})
			}
		}
	}

	// Automations not bound to any known room still get shown (no header).
	for _, automation := range m.automations {
		if automation.RoomID == "" {
			m.flatList = append(m.flatList, automationItem{automation: automation})
		}
	}

	// Reset selection
	m.selected = 0
	// Skip to first automation (not header)
	for i, item := range m.flatList {
		if !item.isHeader {
			m.selected = i
			break
		}
	}
}

// Update handles messages: space toggles enabled ("e" reserved for edit mode).
func (m AutomationsModel) Update(msg tea.Msg) (AutomationsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "t", "q":
			return m, func() tea.Msg { return messages.HideAutomationsMsg{} }

		case "up", "k":
			m.movePrev()

		case "down", "j":
			m.moveNext()

		case " ":
			if m.selected >= 0 && m.selected < len(m.flatList) {
				item := m.flatList[m.selected]
				if !item.isHeader && item.automation != nil {
					id := item.automation.ID
					return m, func() tea.Msg {
						return messages.ToggleAutomationMsg{AutomationID: id}
					}
				}
			}
		}
	}

	return m, nil
}

func (m *AutomationsModel) moveNext() {
	for i := m.selected + 1; i < len(m.flatList); i++ {
		if !m.flatList[i].isHeader {
			m.selected = i
			return
		}
	}
}

func (m *AutomationsModel) movePrev() {
	for i := m.selected - 1; i >= 0; i-- {
		if !m.flatList[i].isHeader {
			m.selected = i
			return
		}
	}
}

// View renders the automations modal
func (m AutomationsModel) View() string {
	var b strings.Builder

	// Modal title - show room name if filtering
	title := "Automations"
	if m.filterRoomName != "" {
		title = m.filterRoomName + " Automations"
	}
	b.WriteString(styles.StyleModalTitle.Render(title))
	b.WriteString("\n\n")

	// Automation list (names padded so detail columns align like the main screen)
	maxName := 0
	for _, item := range m.flatList {
		if !item.isHeader && item.automation != nil {
			if l := len(item.automation.Name); l > maxName {
				maxName = l
			}
		}
	}
	for i, item := range m.flatList {
		if item.isHeader {
			b.WriteString(styles.StyleRoomTitle.Render(item.roomName))
			b.WriteString("\n")
			continue
		}

		nameStyle := styles.StyleSceneItem
		detailStyle := styles.StyleTextMuted
		statusStyle := styles.StyleStatusOff
		cursor := "  "
		if item.automation != nil && item.automation.Enabled {
			statusStyle = styles.StyleStatusOn
		}
		if i == m.selected {
			nameStyle = styles.StyleSceneItemSelected
			detailStyle = styleAutomationDetailSelected
			statusStyle = styleAutomationStatusSelected
			cursor = "> "
		}

		a := item.automation
		name := a.Name + strings.Repeat(" ", maxName-len(a.Name))
		var info []string
		if a.Kind != "" {
			info = append(info, a.Kind)
		}
		if a.Schedule != "" {
			info = append(info, a.Schedule)
		}
		if a.Fade != "" {
			info = append(info, a.Fade)
		}
		state := "off"
		if a.Enabled {
			state = "on"
		}
		row := nameStyle.Render(name) + "  " +
			detailStyle.Render(strings.Join(info, " • ")+" • ") +
			statusStyle.Render(state)

		b.WriteString(cursor + row + "\n")
	}

	if len(m.flatList) == 0 {
		b.WriteString(styles.StyleTextMuted.Render("No automations found"))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(styles.StyleHelp.Render("↑/↓ navigate • space toggle • esc close"))

	// Wrap in modal style - responsive width (60-80% of screen, 40-60 chars)
	content := b.String()
	modalWidth := m.width * 70 / 100
	if modalWidth < 40 {
		modalWidth = 40
	}
	if modalWidth > 60 {
		modalWidth = 60
	}
	modal := styles.StyleModal.Width(modalWidth).Render(content)

	// Center in screen
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, modal)
}
