package api

import (
	"context"

	"github.com/angristan/hue-tui/internal/models"
)

// BridgeClient defines the interface for interacting with a Hue bridge.
// This abstraction allows for both real bridge connections and demo mode.
type BridgeClient interface {
	// FetchAll retrieves all rooms and scenes from the bridge
	FetchAll(ctx context.Context) ([]*models.Room, []*models.Scene, error)

	// GetZones retrieves all zones from the bridge (read-only; empty when none)
	GetZones(ctx context.Context) ([]*models.Room, error)

	// GetAutomations retrieves all behavior_instance automations (read-only)
	GetAutomations(ctx context.Context) ([]*models.Automation, error)

	// SetAutomationEnabled flips one automation (PUT enabled flag)
	SetAutomationEnabled(ctx context.Context, id string, enabled bool) error

	// SetAutomationConfig writes a modified configuration object (partial PUT)
	SetAutomationConfig(ctx context.Context, id string, config map[string]any) error

	// CreateAutomation posts a new disabled timer (POST behavior_instance)
	CreateAutomation(ctx context.Context, req CreateAutomationRequest) (string, error)

	// DeleteAutomation removes one automation by ID (DELETE)
	DeleteAutomation(ctx context.Context, id string) error

	// GetControls retrieves button controls with state and bindings (read-only)
	GetControls(ctx context.Context) ([]*models.ControlDevice, error)

	// Light control methods
	SetLightOn(ctx context.Context, lightID string, on bool) error
	SetLightBrightness(ctx context.Context, lightID string, brightness int) error
	SetLightColorTemp(ctx context.Context, lightID string, mirek int) error
	SetLightColorXY(ctx context.Context, lightID string, x, y float64) error
	SetLightColorHS(ctx context.Context, lightID string, hue uint16, sat uint8) error

	// Group control
	SetGroupedLightOn(ctx context.Context, groupedLightID string, on bool) error

	// Scene control
	ActivateScene(ctx context.Context, sceneID string) error
	ActivateSceneDynamic(ctx context.Context, sceneID string) error

	// Metadata
	Host() string
	BridgeID() string
}

// Compile-time check that HueBridge implements BridgeClient
var _ BridgeClient = (*HueBridge)(nil)
