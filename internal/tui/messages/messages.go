package messages

import (
	"github.com/angristan/hue-tui/internal/api"
	"github.com/angristan/hue-tui/internal/models"
)

// BridgeConnectedMsg indicates successful bridge connection
type BridgeConnectedMsg struct {
	Bridge api.BridgeClient
	AppKey string
}

// DataFetchedMsg contains fetched data from the bridge
type DataFetchedMsg struct {
	Rooms  []*models.Room
	Scenes []*models.Scene
	Zones  []*models.Room // Kind == "zone"; empty when the bridge has none
}

// AutomationsFetchedMsg contains fetched automations (lazy, after DataFetchedMsg)
type AutomationsFetchedMsg struct {
	Automations []*models.Automation
}

// ControlsFetchedMsg contains fetched button controls (lazy)
type ControlsFetchedMsg struct {
	Controls []*models.ControlDevice
}

// ErrorMsg indicates an error occurred
type ErrorMsg struct {
	Err error
}

// ShowScenesMsg requests showing the scenes modal
type ShowScenesMsg struct {
	RoomID string // Filter scenes to this room (empty = show all)
}

// HideScenesMsg requests hiding the scenes modal
type HideScenesMsg struct{}

// ShowAutomationsMsg requests showing the automations modal
type ShowAutomationsMsg struct {
	RoomID string // Filter automations to this room (empty = show all)
}

// HideAutomationsMsg requests hiding the automations modal
type HideAutomationsMsg struct{}

// ShowControlsMsg requests showing the controls modal
type ShowControlsMsg struct{}

// HideControlsMsg requests hiding the controls modal
type HideControlsMsg struct{}

// ToggleAutomationMsg requests flipping one automation's enabled flag
type ToggleAutomationMsg struct {
	AutomationID string
}

// EditAutomationMsg requests writing an edited schedule/fade to one automation
type EditAutomationMsg struct {
	AutomationID string
	Edit         api.AutomationEdit
}

// AddAutomationMsg requests creating a disabled timer (room prefilled by UI)
type AddAutomationMsg struct {
	Name         string
	RoomID       string
	Hour, Minute int
	Days         []string
}

// DeleteAutomationMsg requests deleting one automation (confirmed in UI)
type DeleteAutomationMsg struct {
	AutomationID string
}

// SceneActivatedMsg indicates a scene was activated
type SceneActivatedMsg struct {
	SceneID string
}

// SceneDynamicMsg requests a dynamic (animated) scene recall
type SceneDynamicMsg struct {
	SceneID string
}

// RefreshMsg requests a data refresh
type RefreshMsg struct{}

// LightUpdateMsg indicates a light state change
type LightUpdateMsg struct {
	LightID    string
	On         *bool
	Brightness *int
	ColorTemp  *int
	ColorXY    *struct{ X, Y float64 }
}
