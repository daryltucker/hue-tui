package screens

import (
	"fmt"
	"strings"

	"github.com/angristan/hue-tui/internal/api"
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

	// Inline edit mode (time/days/fade form over the selected row)
	editing       bool
	editID        string
	editTitle     string
	editField     int // meaning depends on creating (below)
	editTime      string
	editDays      [7]bool
	editDayCursor int // Mon..Sun cursor inside the days field
	editFade      string
	editEndNote   string
	editErr       string

	// Create mode (shares time/days form state; fields: 0=name,1=time,2=days)
	creating       bool
	createName     string
	createRoomID   string
	createRoomName string

	// Delete confirm (y/n on the named target; nothing else confirms)
	confirming  bool
	confirmID   string
	confirmName string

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

// Update handles messages: space toggles, "e" edits, "a" adds, "d" deletes.
func (m AutomationsModel) Update(msg tea.Msg) (AutomationsModel, tea.Cmd) {
	if m.confirming {
		return m.updateConfirm(msg)
	}
	if m.editing || m.creating {
		return m.updateEditing(msg)
	}
	switch msg := msg.(type) {
	case tea.MouseMsg:
		// Clicks select rows (headers ignored); wheel moves. Forms and the
		// delete prompt stay keyboard-driven, so clicks miss while they edit.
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
			if idx := modalRowAtY(m.View(), "Automations", len(m.flatList), msg.Y); idx >= 0 && !m.flatList[idx].isHeader {
				m.selected = idx
			}
			return m, nil
		}
		return m, nil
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

		case "e":
			m.beginEdit()

		case "a":
			m.beginCreate()

		case "d":
			m.beginConfirm()
		}
	}

	return m, nil
}

// beginEdit opens the inline form seeded from the selected automation.
// Shapes with nothing editable (switch bindings) ignore the key.
func (m *AutomationsModel) beginEdit() {
	if m.selected < 0 || m.selected >= len(m.flatList) {
		return
	}
	item := m.flatList[m.selected]
	if item.isHeader || item.automation == nil {
		return
	}
	timeStr, days, fade, endNote, ok := api.EditableSchedule(item.automation.Config)
	if !ok {
		return
	}
	m.editing = true
	m.editID = item.automation.ID
	m.editTitle = item.automation.Name
	m.editField = 0
	m.editTime = timeStr
	m.editDays = days
	m.editDayCursor = 0
	m.editFade = fade
	m.editEndNote = endNote
	m.editErr = ""
}

// presetOrder cycles day presets under the "p" key.
var presetOrder = [][7]bool{
	{true, true, true, true, true, false, false},    // Weekdays
	{false, false, false, false, false, true, true}, // Weekends
	{true, true, true, true, true, true, true},      // Daily
}

// nextPreset returns the preset after the current mask (custom → Weekdays).
func nextPreset(mask [7]bool) [7]bool {
	for i, p := range presetOrder {
		if mask == p {
			return presetOrder[(i+1)%len(presetOrder)]
		}
	}
	return presetOrder[0]
}

// fieldKind names the focused form field: create mode is name/time/days,
// edit mode is time/days/fade.
func (m *AutomationsModel) fieldKind() string {
	if m.creating {
		switch m.editField {
		case 0:
			return "name"
		case 1:
			return "time"
		default:
			return "days"
		}
	}
	switch m.editField {
	case 0:
		return "time"
	case 1:
		return "days"
	default:
		return "fade"
	}
}

// textField returns the active text buffer, or nil for the days field.
func (m *AutomationsModel) textField() *string {
	if m.creating {
		switch m.editField {
		case 0:
			return &m.createName
		case 1:
			return &m.editTime
		}
		return nil
	}
	switch m.editField {
	case 0:
		return &m.editTime
	case 2:
		return &m.editFade
	}
	return nil
}

// updateEditing handles keys while the inline form (edit or create) is open.
func (m AutomationsModel) updateEditing(msg tea.Msg) (AutomationsModel, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch km.String() {
	case "esc":
		m.editing, m.creating = false, false
		m.editErr = ""
		return m, nil

	case "tab":
		m.editField = (m.editField + 1) % 3
		return m, nil

	case "enter":
		if m.creating {
			return m.commitCreate()
		}
		return m.commitEdit()

	case "backspace":
		if buf := m.textField(); buf != nil {
			*buf = backspace(*buf)
		}
		return m, nil
	}

	// NOTE: up/k/down/j are deliberately NOT intercepted above. Bubble Tea does
	// no focus routing, so an early return here would eat keystrokes meant for
	// text (the name field lost j/k exactly this way). Nudge keys dispatch on
	// field kind below instead.

	// Days field: arrows/h/l move the day cursor, space flips it, 1-7 flip
	// directly, p cycles Weekdays → Weekends → Daily presets.
	if m.fieldKind() == "days" {
		switch km.String() {
		case "left", "h":
			if m.editDayCursor > 0 {
				m.editDayCursor--
			}
		case "right", "l":
			if m.editDayCursor < 6 {
				m.editDayCursor++
			}
		case " ":
			m.editDays[m.editDayCursor] = !m.editDays[m.editDayCursor]
		case "p":
			m.editDays = nextPreset(m.editDays)
		default:
			if n := dayNumber(km.String()); n >= 0 {
				m.editDays[n] = !m.editDays[n]
			}
		}
		return m, nil
	}

	// Time/fade fields: arrows nudge, everything else falls to typing.
	if m.fieldKind() == "time" || m.fieldKind() == "fade" {
		switch km.String() {
		case "up", "k", "down", "j":
			m.nudge(km.String())
			return m, nil
		}
	}

	// Text fields accept their rune sets; space is ignored here
	// (it never toggles inside the form).
	if s := km.String(); len(s) == 1 {
		switch m.fieldKind() {
		case "name":
			if s[0] >= 32 && s[0] < 127 && len(m.createName) < 40 {
				m.createName += s
			}
		case "time":
			if isEditRune(0, s[0]) && len(m.editTime) < 5 {
				m.editTime += s
			}
		case "fade":
			if isEditRune(2, s[0]) && len(m.editFade) < 4 {
				m.editFade += s
			}
		}
	}
	return m, nil
}

func backspace(s string) string {
	if s == "" {
		return s
	}
	return s[:len(s)-1]
}

// fadePresets are the nudge steps for the fade field (empty = leave unchanged).
var fadePresets = []string{"5m", "10m", "15m", "20m", "30m", "45m", "1h"}

var fadePresetSecs = []int{300, 600, 900, 1200, 1800, 2700, 3600}

// nudge adjusts the focused field without typing: time moves ±15 min (wrapping
// midnight, defaulting 07:00 from empty/garbage), fade steps through presets.
func (m *AutomationsModel) nudge(dir string) {
	up := dir == "up" || dir == "k"
	switch m.fieldKind() {
	case "time":
		total := 7 * 60
		if h, mi, changed, err := api.ParseTimeText(m.editTime); err == nil && changed {
			total = h*60 + mi
		}
		if up {
			total += 15
		} else {
			total -= 15
		}
		total = ((total % 1440) + 1440) % 1440
		m.editTime = fmt.Sprintf("%02d:%02d", total/60, total%60)
	case "fade":
		cur, _ := api.ParseFadeText(m.editFade)
		m.editFade = stepFadePreset(cur, up)
	}
}

// stepFadePreset moves through presets from the current value (nil/empty starts
// at an end). Unknown custom values snap to the nearest preset in the direction.
func stepFadePreset(cur *int, up bool) string {
	if cur == nil {
		if up {
			return fadePresets[0]
		}
		return fadePresets[len(fadePresets)-1]
	}
	if up {
		for i, s := range fadePresetSecs {
			if s > *cur {
				return fadePresets[i]
			}
		}
		return fadePresets[len(fadePresets)-1]
	}
	for i := len(fadePresetSecs) - 1; i >= 0; i-- {
		if fadePresetSecs[i] < *cur {
			return fadePresets[i]
		}
	}
	return fadePresets[0]
}

// dayNumber maps "1".."7" to Mon..Sun indexes, -1 otherwise.
func dayNumber(s string) int {
	if len(s) == 1 && s[0] >= '1' && s[0] <= '7' {
		return int(s[0] - '1')
	}
	return -1
}

// isEditRune gates typed input per field: digits+colon for time, digits+m/h/s for fade.
func isEditRune(field int, c byte) bool {
	switch field {
	case 0:
		return c >= '0' && c <= '9' || c == ':'
	case 2:
		return c >= '0' && c <= '9' || c == 'm' || c == 'h' || c == 's'
	}
	return false
}

// commitEdit validates the form and emits the write request. Validation failures
// stay in the form with an error line; nothing is sent half-valid.
func (m AutomationsModel) commitEdit() (AutomationsModel, tea.Cmd) {
	hour, minute, changed, err := api.ParseTimeText(m.editTime)
	if err != nil {
		m.editErr = err.Error()
		return m, nil
	}
	fade, err := api.ParseFadeText(m.editFade)
	if err != nil {
		m.editErr = err.Error()
		return m, nil
	}
	edit := api.AutomationEdit{Days: api.WeekdaysFromMask(m.editDays)}
	if changed {
		edit.HasTime = true
		edit.Hour, edit.Minute = hour, minute
	}
	edit.FadeSeconds = fade
	id := m.editID
	m.editing = false
	m.editErr = ""
	return m, func() tea.Msg {
		return messages.EditAutomationMsg{AutomationID: id, Edit: edit}
	}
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

	if m.editing {
		b.WriteString("\n")
		b.WriteString(styles.StyleModalTitle.Render("Editing " + m.editTitle))
		b.WriteString("\n")
		b.WriteString(m.editRow("time:", m.editTime, m.editField == 0, "(↑/↓ ±15m)"))
		b.WriteString("\n")
		b.WriteString(m.editDaysRow(m.editField == 1))
		b.WriteString("\n")
		b.WriteString(m.editRow("fade:", m.editFade, m.editField == 2, "(↑/↓ presets)"))
		if m.editEndNote != "" {
			b.WriteString("  " + styles.StyleTextMuted.Render("("+m.editEndNote+")"))
		}
		b.WriteString("\n")
		if m.editErr != "" {
			b.WriteString(styles.StyleError.Render(m.editErr))
			b.WriteString("\n")
		}
	}

	if m.creating {
		b.WriteString("\n")
		b.WriteString(styles.StyleModalTitle.Render("New timer in " + m.createRoomName + " (disabled)"))
		b.WriteString("\n")
		b.WriteString(m.editRow("name:", m.createName, m.editField == 0, "(required)"))
		b.WriteString("\n")
		b.WriteString(m.editRow("time:", m.editTime, m.editField == 1, "(↑/↓ ±15m)"))
		b.WriteString("\n")
		b.WriteString(m.editDaysRow(m.editField == 2))
		b.WriteString("\n")
		if m.editErr != "" {
			b.WriteString(styles.StyleError.Render(m.editErr))
			b.WriteString("\n")
		}
	}

	if m.confirming {
		b.WriteString("\n")
		b.WriteString(styles.StyleError.Render(fmt.Sprintf("Delete '%s'? (y = delete, n = keep)", m.confirmName)))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	help := "↑/↓ navigate • space toggle • e edit • a add • d delete • esc close"
	if m.editing || m.creating {
		help = "tab field • enter save • esc cancel"
	}
	b.WriteString(styles.StyleHelp.Render(help))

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

// editRow renders one form row: brackets mark the focused field, never a block.
// The focused row carries its own hint so keys stay discoverable in place.
func (m AutomationsModel) editRow(label, value string, focused bool, hint string) string {
	if focused {
		row := styles.StylePrimary.Render(label) + " [" + value + "_]"
		if hint != "" {
			row += "  " + styles.StyleTextMuted.Render(hint)
		}
		return row
	}
	return styles.StyleTextMuted.Render(label) + "  " + value
}

// editDaysRow renders Mon..Sun with a cursor: on=primary letter, off=dim,
// cursor day wrapped in brackets. No background blocks anywhere in the form.
func (m AutomationsModel) editDaysRow(focused bool) string {
	label := "days:"
	if focused {
		label = styles.StylePrimary.Render(label)
	} else {
		label = styles.StyleTextMuted.Render(label)
	}
	var days strings.Builder
	for i, letter := range "MTWTFSS" {
		l := string(letter)
		if m.editDays[i] {
			l = styles.StylePrimary.Render(l)
		} else {
			l = styles.StyleTextMuted.Render(l)
		}
		if focused && i == m.editDayCursor {
			l = "[" + l + "]"
		} else {
			l = " " + l + " "
		}
		days.WriteString(l)
	}
	hint := "(1-7)"
	if focused {
		hint += " ←/→ • space • p preset"
	}
	return label + " " + days.String() + styles.StyleTextMuted.Render(hint)
}

// beginCreate opens the create form: new DISABLED timer, room prefilled from the
// filter (or first room), 07:00 weekdays defaults. Fade is intentionally absent:
// v1 creates scene timers only, which carry no fade.
func (m *AutomationsModel) beginCreate() {
	roomID := m.filterRoomID
	if roomID == "" && len(m.rooms) > 0 {
		roomID = m.rooms[0].ID
	}
	if roomID == "" {
		return
	}
	roomName := m.filterRoomName
	if roomName == "" {
		for _, room := range m.rooms {
			if room.ID == roomID {
				roomName = room.Name
				break
			}
		}
	}
	m.creating = true
	m.createRoomID, m.createRoomName = roomID, roomName
	m.createName = ""
	m.editTime = "07:00"
	m.editDays = [7]bool{true, true, true, true, true, false, false}
	m.editDayCursor = 0
	m.editField = 0
	m.editErr = ""
}

// beginConfirm arms delete confirmation for the selected row (nothing deletes
// without an explicit "y").
func (m *AutomationsModel) beginConfirm() {
	if m.selected < 0 || m.selected >= len(m.flatList) {
		return
	}
	item := m.flatList[m.selected]
	if item.isHeader || item.automation == nil {
		return
	}
	m.confirming = true
	m.confirmID = item.automation.ID
	m.confirmName = item.automation.Name
}

// updateConfirm handles the delete prompt: "y" deletes, "n"/esc keeps,
// anything else holds the prompt (fat fingers must not confirm).
func (m AutomationsModel) updateConfirm(msg tea.Msg) (AutomationsModel, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "y":
			id := m.confirmID
			m.confirming = false
			return m, func() tea.Msg {
				return messages.DeleteAutomationMsg{AutomationID: id}
			}
		case "n", "esc":
			m.confirming = false
			return m, nil
		}
	}
	return m, nil
}

// commitCreate validates the create form and emits the request. Creates are
// always disabled timers; the user enables explicitly afterwards with space.
func (m AutomationsModel) commitCreate() (AutomationsModel, tea.Cmd) {
	name := strings.TrimSpace(m.createName)
	if name == "" {
		m.editErr = "name is required"
		return m, nil
	}
	hour, minute, changed, err := api.ParseTimeText(m.editTime)
	if err != nil {
		m.editErr = err.Error()
		return m, nil
	}
	if !changed {
		m.editErr = "time is required (HH:MM)"
		return m, nil
	}
	days := api.WeekdaysFromMask(m.editDays)
	if len(days) == 0 {
		m.editErr = "pick at least one day"
		return m, nil
	}
	roomID := m.createRoomID
	m.creating = false
	m.editErr = ""
	return m, func() tea.Msg {
		return messages.AddAutomationMsg{
			Name: name, RoomID: roomID,
			Hour: hour, Minute: minute, Days: days,
		}
	}
}
