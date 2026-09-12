package models

import "encoding/json"

// Automation is a read-only view of one bridge behavior_instance:
// wake-up fades, sleep timers, scheduled scene recalls, switch bindings.
// v1 is display-only: no field here is ever written back to the bridge.
type Automation struct {
	// ID is the bridge resource ID (opaque, never displayed raw).
	ID string
	// Name is the user-visible name from the Hue app (e.g. "Weekday").
	Name string
	// Kind is derived from the configuration shape: Wake-up, Sleep timer,
	// Scene timer, Switch, or Automation (fallback).
	Kind string
	// RoomID is the target room resource ID, "" when not room-bound.
	RoomID string
	// RoomName is resolved after fetch (may be "" when rooms are unknown).
	RoomName string
	// Enabled mirrors the bridge `enabled` flag.
	Enabled bool
	// Status mirrors the bridge `status` (e.g. running, disabled).
	Status string
	// Schedule is a human string, e.g. "06:00 Weekdays" or "until 22:00 Daily".
	Schedule string
	// Fade is a human string, e.g. "30m fade-in". "" when the automation has none.
	Fade string
	// ButtonCount is the number of configured buttons (switch bindings only).
	ButtonCount int
	// ScriptID identifies the bridge behavior family (wake-up, timer, button…).
	// Retained (never displayed) so creates can reuse a sibling's script.
	ScriptID string
	// Config is the raw bridge configuration object. Edit round-trips modify a copy
	// of this and PUT it back; it is never displayed and never committed anywhere.
	Config json.RawMessage
}

// AutomationsByRoom groups automations by room ID.
func AutomationsByRoom(automations []*Automation) map[string][]*Automation {
	grouped := make(map[string][]*Automation)
	for _, a := range automations {
		grouped[a.RoomID] = append(grouped[a.RoomID], a)
	}
	return grouped
}
