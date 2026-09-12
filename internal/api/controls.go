package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/angristan/hue-tui/internal/models"
)

// controlDeviceResource is the read-only subset of the CLIP v2 device resource
// needed to find button services. (GetDevices in client.go serves light-owner
// resolution; this stays separate so neither path disturbs the other.)
type controlDeviceResource struct {
	ID       string `json:"id"`
	Metadata struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Services []struct {
		Rid   string `json:"rid"`
		Rtype string `json:"rtype"`
	} `json:"services"`
}

// buttonResource is the read-only subset of the CLIP v2 button resource.
type buttonResource struct {
	ID       string `json:"id"`
	Metadata struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Button struct {
		LastEvent string `json:"last_event"`
		Report    struct {
			Updated string `json:"updated"`
			Event   string `json:"event"`
		} `json:"button_report"`
	} `json:"button"`
}

func getJSON(ctx context.Context, b *HueBridge, path string, out any, what string) error {
	resp, err := b.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return fmt.Errorf("failed to get %s: %w", what, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return fmt.Errorf("failed to decode %s response: %w", what, err)
	}
	if len(apiResp.Errors) > 0 {
		return fmt.Errorf("API error: %s", apiResp.Errors[0].Description)
	}
	if err := json.Unmarshal(apiResp.Data, out); err != nil {
		return fmt.Errorf("failed to parse %s: %w", what, err)
	}
	return nil
}

// summarizeBinding reduces one behavior button slot to a short action label.
// Shapes observed live 2026-09-12: {"action": "all_off"},
// {"scene_cycle_extended": …}, {"time_based_extended": …}, {"recall_*": …}.
func summarizeBinding(slot map[string]json.RawMessage) string {
	triggers := []string{"on_short_release", "on_long_release", "on_short_press", "on_long_press"}
	pick := func() map[string]json.RawMessage {
		for _, t := range triggers {
			if inner, ok := slot[t]; ok {
				var m map[string]json.RawMessage
				if json.Unmarshal(inner, &m) == nil {
					return m
				}
			}
		}
		return nil
	}
	inner := pick()
	if inner == nil {
		return "—"
	}
	if a, ok := inner["action"]; ok {
		var s string
		if json.Unmarshal(a, &s) == nil && s != "" {
			return s
		}
	}
	for k := range inner {
		switch {
		case strings.Contains(k, "scene_cycle"):
			return "scene_cycle"
		case strings.Contains(k, "time_based"):
			return "time_based"
		case strings.Contains(k, "recall"):
			return "recall"
		}
		return k
	}
	return "—"
}

// ageShort renders a timestamp as "now"/"5m"/"2h"/"3d" against now ("" if bad).
func ageShort(updated string, now time.Time) string {
	if updated == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, updated)
	if err != nil {
		return ""
	}
	d := now.Sub(t)
	if d < 0 {
		return ""
	}
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// GetControls retrieves button controls with per-button state and bindings.
// Read-only: 1 device list + 1 behavior list + 1 GET per button service.
// Button index follows device service order (matches the physical 1-4 layout).
func (b *HueBridge) GetControls(ctx context.Context) ([]*models.ControlDevice, error) {
	var devices []controlDeviceResource
	if err := getJSON(ctx, b, "/clip/v2/resource/device", &devices, "devices"); err != nil {
		return nil, err
	}
	var behaviors []behaviorInstanceResource
	if err := getJSON(ctx, b, "/clip/v2/resource/behavior_instance", &behaviors, "behaviors"); err != nil {
		return nil, err
	}
	bindings := map[string]string{}
	for _, bi := range behaviors {
		rawCfg, err := json.Marshal(bi.Configuration)
		if err != nil {
			continue
		}
		var cfgShape struct {
			Buttons map[string]map[string]json.RawMessage `json:"buttons"`
		}
		if err := json.Unmarshal(rawCfg, &cfgShape); err != nil {
			continue
		}
		for rid, slot := range cfgShape.Buttons {
			bindings[rid] = summarizeBinding(slot)
		}
	}

	var out []*models.ControlDevice
	for _, d := range devices {
		var btnRIDs []string
		for _, s := range d.Services {
			if s.Rtype == "button" {
				btnRIDs = append(btnRIDs, s.Rid)
			}
		}
		if len(btnRIDs) == 0 {
			continue
		}
		dev := &models.ControlDevice{ID: d.ID, Name: d.Metadata.Name}
		for i, rid := range btnRIDs {
			var btn buttonResource
			if err := getJSON(ctx, b, "/clip/v2/resource/button/"+rid, &btn, "button"); err != nil {
				return nil, err
			}
			binding, ok := bindings[rid]
			if !ok {
				binding = "—"
			}
			updated := btn.Button.Report.Updated
			dev.Buttons = append(dev.Buttons, models.ControlButton{
				Index:     i + 1,
				Binding:   binding,
				LastEvent: btn.Button.LastEvent,
				Age:       ageShort(updated, time.Now()),
			})
		}
		out = append(out, dev)
	}
	return out, nil
}

// demoControls mirrors a two-switch home (shapes from the live bridge).
var demoControls = []*models.ControlDevice{
	{ID: "dev-tap-1", Name: "Tap Switch", Buttons: []models.ControlButton{
		{Index: 1, Binding: "all_off", LastEvent: "short_release", Age: "2h"},
		{Index: 2, Binding: "scene_cycle", LastEvent: "short_release", Age: "2h"},
		{Index: 3, Binding: "time_based", LastEvent: "initial_press", Age: "3d"},
		{Index: 4, Binding: "recall", LastEvent: "", Age: ""},
	}},
	{ID: "dev-tap-2", Name: "Tap Switch 2", Buttons: []models.ControlButton{
		{Index: 1, Binding: "—", LastEvent: "", Age: ""},
		{Index: 2, Binding: "—", LastEvent: "", Age: ""},
		{Index: 3, Binding: "—", LastEvent: "", Age: ""},
		{Index: 4, Binding: "—", LastEvent: "", Age: ""},
	}},
}

// GetControls returns the demo controls (deep copies).
func (d *DemoBridge) GetControls(ctx context.Context) ([]*models.ControlDevice, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := make([]*models.ControlDevice, len(demoControls))
	for i, dev := range demoControls {
		cp := *dev
		cp.Buttons = append([]models.ControlButton(nil), dev.Buttons...)
		out[i] = &cp
	}
	return out, nil
}
