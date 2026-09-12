package api

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/angristan/hue-tui/internal/models"
)

// zoneResource mirrors roomResource: Hue zones share the room JSON shape
// (id, metadata, children devices, grouped_light service). Fields stay optional
// so firmware variations decode instead of failing.
type zoneResource struct {
	ID       string `json:"id"`
	Metadata struct {
		Name      string `json:"name"`
		Archetype string `json:"archetype"`
	} `json:"metadata"`
	Children []struct {
		Rid   string `json:"rid"`
		Rtype string `json:"rtype"`
	} `json:"children"`
	Services []struct {
		Rid   string `json:"rid"`
		Rtype string `json:"rtype"`
	} `json:"services"`
}

func (r *zoneResource) toModel() *models.Room {
	room := &models.Room{
		ID:   r.ID,
		Name: r.Metadata.Name,
		Kind: "zone",
	}

	// Find grouped_light service for zone-level control
	for _, svc := range r.Services {
		if svc.Rtype == "grouped_light" {
			room.GroupedLightID = svc.Rid
			break
		}
	}

	// Collect device IDs from children
	for _, child := range r.Children {
		if child.Rtype == "device" {
			room.DeviceIDs = append(room.DeviceIDs, child.Rid)
		}
	}

	return room
}

// GetZones retrieves all zones from the bridge (read-only).
// Bridges without zones return an empty list (verified: 0 zones here).
func (b *HueBridge) GetZones(ctx context.Context) (zones []*models.Room, err error) {
	resp, err := b.doRequest(ctx, "GET", "/clip/v2/resource/zone", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get zones: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close response body: %w", cerr)
		}
	}()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode zones response: %w", err)
	}

	if len(apiResp.Errors) > 0 {
		return nil, fmt.Errorf("API error: %s", apiResp.Errors[0].Description)
	}

	var rawZones []zoneResource
	if err := json.Unmarshal(apiResp.Data, &rawZones); err != nil {
		return nil, fmt.Errorf("failed to parse zones: %w", err)
	}

	result := make([]*models.Room, len(rawZones))
	for i, raw := range rawZones {
		result[i] = raw.toModel()
	}

	return result, nil
}

// demoZoneIDs anchors the fixture zone to real demo lights (shared pointers,
// so toggles stay consistent across rooms and zones).
func demoZoneLights(d *DemoBridge) []*models.Light {
	var out []*models.Light
	for _, room := range d.rooms {
		if len(room.Lights) > 0 {
			out = append(out, room.Lights[0])
		}
		if len(out) == 2 {
			break
		}
	}
	return out
}

// GetZones returns the demo zone (empty when fewer than 2 rooms have lights).
func (d *DemoBridge) GetZones(ctx context.Context) ([]*models.Room, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	lights := demoZoneLights(d)
	if len(lights) < 2 {
		return nil, nil
	}
	zone := &models.Room{
		ID:             "zone-downstairs",
		Name:           "Downstairs",
		Kind:           "zone",
		GroupedLightID: "grouped-downstairs",
		Lights:         lights,
	}
	zone.UpdateState()
	return []*models.Room{zone}, nil
}
