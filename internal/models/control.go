package models

// ControlDevice is a read-only view of a button control (Hue tap switch).
// v1 shows per-button state and bindings; there are no writes.
type ControlDevice struct {
	// ID is the bridge device resource ID (opaque, never displayed raw).
	ID string
	// Name is the user-visible device name (e.g. "Office Switch").
	Name string
	// Buttons in physical order (1-based Index).
	Buttons []ControlButton
}

// ControlButton is one physical button: what it last did, and what it does.
type ControlButton struct {
	// Index is the 1-based position (service order on the device).
	Index int
	// Binding summarizes the configured action: all_off, scene_cycle,
	// time_based, recall, or "—" when unconfigured/unknown.
	Binding string
	// LastEvent is the most recent press kind (short_release, initial_press…).
	LastEvent string
	// Age is the human age of the last event ("2h", "3d"), "" when never/unknown.
	Age string
}
