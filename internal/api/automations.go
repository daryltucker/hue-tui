package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/angristan/hue-tui/internal/models"
)

// behaviorInstanceResource is the read-only subset of the CLIP v2
// behavior_instance resource: wake-up fades, sleep timers, scheduled scene
// recalls, switch bindings. v1 never writes; unknown fields are ignored so
// new bridge firmware stays decodable.
type behaviorInstanceResource struct {
	ID       string `json:"id"`
	Metadata struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Enabled       bool   `json:"enabled"`
	Status        string `json:"status"`
	Configuration struct {
		FadeInDuration  *durationSeconds           `json:"fade_in_duration"`
		FadeOutDuration *durationSeconds           `json:"fade_out_duration"`
		When            *whenBlock                 `json:"when"`
		WhenExtended    *whenExtBlock              `json:"when_extended"`
		Where           []groupRef                 `json:"where"`
		What            []whatRef                  `json:"what"`
		Buttons         map[string]json.RawMessage `json:"buttons"`
	} `json:"configuration"`
}

type durationSeconds struct {
	Seconds int `json:"seconds"`
}

type clockTime struct {
	Hour   int `json:"hour"`
	Minute int `json:"minute"`
	Second int `json:"second"`
}

type timePoint struct {
	Time clockTime `json:"time"`
	Type string    `json:"type"`
}

type whenBlock struct {
	RecurrenceDays []string  `json:"recurrence_days"`
	TimePoint      timePoint `json:"time_point"`
}

type transPoint struct {
	TimePoint  timePoint        `json:"time_point"`
	Transition *durationSeconds `json:"transition"`
}

type whenExtBlock struct {
	RecurrenceDays []string         `json:"recurrence_days"`
	StartAt        *transPoint      `json:"start_at"`
	EndAt          *transPoint      `json:"end_at"`
	Randomization  *durationSeconds `json:"randomization"`
}

type groupRef struct {
	Group struct {
		Rid   string `json:"rid"`
		Rtype string `json:"rtype"`
	} `json:"group"`
}

type whatRef struct {
	Group struct {
		Rid   string `json:"rid"`
		Rtype string `json:"rtype"`
	} `json:"group"`
	Recall *struct {
		Rid   string `json:"rid"`
		Rtype string `json:"rtype"`
	} `json:"recall"`
}

// weekdayOrder canonicalizes recurrence lists for display.
var weekdayOrder = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

var weekdayShort = map[string]string{
	"monday": "Mon", "tuesday": "Tue", "wednesday": "Wed", "thursday": "Thu",
	"friday": "Fri", "saturday": "Sat", "sunday": "Sun",
}

func summarizeDays(days []string) string {
	if len(days) == 0 {
		return ""
	}
	set := make(map[string]bool, len(days))
	for _, d := range days {
		set[strings.ToLower(d)] = true
	}
	if len(set) == 7 {
		return "Daily"
	}
	weekdays := true
	for _, d := range weekdayOrder[:5] {
		if !set[d] {
			weekdays = false
		}
	}
	if weekdays && len(set) == 5 {
		return "Weekdays"
	}
	if len(set) == 2 && set["saturday"] && set["sunday"] {
		return "Weekends"
	}
	var out []string
	for _, d := range weekdayOrder {
		if set[d] {
			out = append(out, weekdayShort[d])
		}
	}
	return strings.Join(out, " ")
}

func fmtClock(t clockTime) string {
	return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
}

func fmtDuration(s int) string {
	if s <= 0 {
		return ""
	}
	if s%3600 == 0 {
		return fmt.Sprintf("%dh", s/3600)
	}
	if s%60 == 0 {
		return fmt.Sprintf("%dm", s/60)
	}
	return fmt.Sprintf("%ds", s)
}

func (r *behaviorInstanceResource) toModel() *models.Automation {
	a := &models.Automation{
		ID:      r.ID,
		Name:    r.Metadata.Name,
		Enabled: r.Enabled,
		Status:  r.Status,
	}
	cfg := r.Configuration

	for _, w := range cfg.Where {
		if w.Group.Rtype == "room" {
			a.RoomID = w.Group.Rid
			break
		}
	}

	hasRecall := false
	for _, w := range cfg.What {
		if w.Recall != nil {
			hasRecall = true
			break
		}
	}

	switch {
	case len(cfg.Buttons) > 0:
		a.Kind = "Switch"
		a.ButtonCount = len(cfg.Buttons)
	case cfg.FadeInDuration != nil:
		a.Kind = "Wake-up"
	case cfg.FadeOutDuration != nil:
		a.Kind = "Sleep timer"
	case hasRecall:
		a.Kind = "Scene timer"
	default:
		a.Kind = "Automation"
	}

	if d := fmtDuration(durationValue(cfg.FadeInDuration)); d != "" {
		a.Fade = d + " fade-in"
	} else if d := fmtDuration(durationValue(cfg.FadeOutDuration)); d != "" {
		a.Fade = d + " fade-out"
	}

	switch {
	case cfg.When != nil:
		when := fmtClock(cfg.When.TimePoint.Time)
		if days := summarizeDays(cfg.When.RecurrenceDays); days != "" {
			when += " " + days
		}
		a.Schedule = when
	case cfg.WhenExtended != nil:
		x := cfg.WhenExtended
		var parts []string
		if x.StartAt != nil {
			parts = append(parts, "from "+fmtClock(x.StartAt.TimePoint.Time))
		}
		if x.EndAt != nil {
			parts = append(parts, "until "+fmtClock(x.EndAt.TimePoint.Time))
		}
		sched := strings.Join(parts, " ")
		if days := summarizeDays(x.RecurrenceDays); days != "" {
			if sched != "" {
				sched += " "
			}
			sched += days
		}
		if x.Randomization != nil {
			if d := fmtDuration(x.Randomization.Seconds); d != "" {
				sched += " ±" + d
			}
		}
		a.Schedule = strings.TrimSpace(sched)
	}

	return a
}

func durationValue(d *durationSeconds) int {
	if d == nil {
		return 0
	}
	return d.Seconds
}

// parseAutomations decodes a raw behavior_instance data array (unit-testable,
// no network).
func parseAutomations(data json.RawMessage) ([]*models.Automation, error) {
	var raw []behaviorInstanceResource
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse automations: %w", err)
	}
	result := make([]*models.Automation, len(raw))
	for i := range raw {
		result[i] = raw[i].toModel()
	}
	return result, nil
}

// GetAutomations retrieves all behavior_instance automations (read-only).
// Note: smart_scene is intentionally not fetched — it carries no automations
// on current bridge firmware and would only add failure surface.
func (b *HueBridge) GetAutomations(ctx context.Context) (automations []*models.Automation, err error) {
	resp, err := b.doRequest(ctx, "GET", "/clip/v2/resource/behavior_instance", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get automations: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close response body: %w", cerr)
		}
	}()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode automations response: %w", err)
	}

	if len(apiResp.Errors) > 0 {
		return nil, fmt.Errorf("API error: %s", apiResp.Errors[0].Description)
	}

	return parseAutomations(apiResp.Data)
}

// SetAutomationEnabled flips one behavior_instance. This is the fork's first bridge
// write: the body is the minimal {"enabled":...} object, proven safe against live firmware
// (PUT of the current value returns 200 with no state change; verified 2026-09-12).
func (b *HueBridge) SetAutomationEnabled(ctx context.Context, id string, enabled bool) (err error) {
	payload, err := json.Marshal(map[string]bool{"enabled": enabled})
	if err != nil {
		return fmt.Errorf("failed to encode automation toggle: %w", err)
	}
	resp, err := b.doRequest(ctx, "PUT", "/clip/v2/resource/behavior_instance/"+id, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to toggle automation: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close response body: %w", cerr)
		}
	}()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return fmt.Errorf("failed to decode automation toggle response: %w", err)
	}
	if len(apiResp.Errors) > 0 {
		return fmt.Errorf("API error: %s", apiResp.Errors[0].Description)
	}
	return nil
}

// demoAutomations mirrors a typical home: wake-up, sleep timer, day recall,
// one disabled timer, one switch binding.
var demoAutomations = []*models.Automation{
	{ID: "auto-weekday", Name: "Weekday", Kind: "Wake-up", RoomID: "room-bedroom", RoomName: "Bedroom", Enabled: true, Status: "running", Schedule: "06:00 Weekdays", Fade: "30m fade-in"},
	{ID: "auto-sleep", Name: "Go to sleep", Kind: "Sleep timer", RoomID: "room-bedroom", RoomName: "Bedroom", Enabled: true, Status: "running", Schedule: "22:00 Daily", Fade: "60m fade-out"},
	{ID: "auto-day", Name: "Day", Kind: "Scene timer", RoomID: "room-living", RoomName: "Living Room", Enabled: true, Status: "running", Schedule: "until 22:00 Daily"},
	{ID: "auto-water", Name: "Water", Kind: "Scene timer", RoomID: "room-office", RoomName: "Office", Enabled: false, Status: "disabled", Schedule: "from 12:00 ±1h"},
	{ID: "auto-tap", Name: "Tap switch", Kind: "Switch", RoomID: "room-living", RoomName: "Living Room", Enabled: true, Status: "running", ButtonCount: 2},
}

// GetAutomations returns the demo automations (copies, no shared mutation).
func (d *DemoBridge) GetAutomations(ctx context.Context) ([]*models.Automation, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return copyAutomations(d.automations), nil
}

// SetAutomationEnabled flips a demo automation (fixture state only).
func (d *DemoBridge) SetAutomationEnabled(ctx context.Context, id string, enabled bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, a := range d.automations {
		if a.ID == id {
			a.Enabled = enabled
			a.Status = "running"
			if !enabled {
				a.Status = "disabled"
			}
		}
	}
	return nil
}

func copyAutomations(in []*models.Automation) []*models.Automation {
	out := make([]*models.Automation, len(in))
	for i, a := range in {
		cp := *a
		out[i] = &cp
	}
	return out
}
