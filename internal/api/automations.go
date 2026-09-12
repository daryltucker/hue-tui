package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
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
	ScriptID      string `json:"script_id"`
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
		ID:       r.ID,
		Name:     r.Metadata.Name,
		Enabled:  r.Enabled,
		Status:   r.Status,
		ScriptID: r.ScriptID,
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
// no network). Each model keeps its raw configuration object so edits can
// round-trip it via applyAutomationEdit.
func parseAutomations(data json.RawMessage) ([]*models.Automation, error) {
	var typed []behaviorInstanceResource
	if err := json.Unmarshal(data, &typed); err != nil {
		return nil, fmt.Errorf("failed to parse automations: %w", err)
	}
	result := make([]*models.Automation, len(typed))
	for i := range typed {
		result[i] = typed[i].toModel()
		rawCfg, err := json.Marshal(typed[i].Configuration)
		if err != nil {
			return nil, fmt.Errorf("failed to parse automations: %w", err)
		}
		result[i].Config = rawCfg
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
// one disabled timer, one switch binding. Each carries a raw Config shaped like
// the live bridge (see tools/hue_inventory.py) so edit flows work in --demo.
var demoAutomations = []*models.Automation{
	{ID: "auto-weekday", Name: "Weekday", Kind: "Wake-up", RoomID: "room-bedroom", RoomName: "Bedroom", Enabled: true, Status: "running", Schedule: "06:00 Weekdays", Fade: "30m fade-in",
		Config: json.RawMessage(`{"fade_in_duration":{"seconds":1800},"when":{"recurrence_days":["monday","tuesday","wednesday","thursday","friday"],"time_point":{"time":{"hour":6,"minute":0,"second":0},"type":"time"}},"where":[{"group":{"rid":"room-bedroom","rtype":"room"}}]}`)},
	{ID: "auto-sleep", Name: "Go to sleep", Kind: "Sleep timer", RoomID: "room-bedroom", RoomName: "Bedroom", Enabled: true, Status: "running", Schedule: "22:00 Daily", Fade: "1h fade-out",
		Config: json.RawMessage(`{"fade_out_duration":{"seconds":3600},"end_state":"turn_off","when":{"recurrence_days":["monday","tuesday","wednesday","thursday","friday","saturday","sunday"],"time_point":{"time":{"hour":22,"minute":0},"type":"time"}},"where":[{"group":{"rid":"room-bedroom","rtype":"room"}}]}`)},
	{ID: "auto-day", Name: "Day", Kind: "Scene timer", RoomID: "room-living", RoomName: "Living Room", Enabled: true, Status: "running", Schedule: "until 22:00 Daily", ScriptID: "script-demo-timer",
		Config: json.RawMessage(`{"what":[{"group":{"rid":"room-living","rtype":"room"},"recall":{"rid":"scene-1","rtype":"scene"}}],"when_extended":{"end_at":{"time_point":{"time":{"hour":22,"minute":0},"type":"time"}},"recurrence_days":["monday","tuesday","wednesday","thursday","friday","saturday","sunday"]},"where":[{"group":{"rid":"room-living","rtype":"room"}}]}`)},
	{ID: "auto-water", Name: "Water", Kind: "Scene timer", RoomID: "room-office", RoomName: "Office", Enabled: false, Status: "disabled", Schedule: "from 12:00 ±1h", ScriptID: "script-demo-timer",
		Config: json.RawMessage(`{"what":[{"group":{"rid":"room-office","rtype":"room"},"recall":{"rid":"scene-2","rtype":"scene"}}],"when_extended":{"recurrence_days":["saturday","sunday"],"start_at":{"time_point":{"time":{"hour":12,"minute":0},"type":"time"}},"randomization":{"seconds":3600}},"where":[{"group":{"rid":"room-office","rtype":"room"}}]}`)},
	{ID: "auto-tap", Name: "Tap switch", Kind: "Switch", RoomID: "room-living", RoomName: "Living Room", Enabled: true, Status: "running", ButtonCount: 2,
		Config: json.RawMessage(`{"buttons":{"b1":{},"b2":{}},"where":[{"group":{"rid":"room-living","rtype":"room"}}]}`)},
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

// AutomationEdit carries validated user edits. Zero/nil means "leave unchanged":
// HasTime gates Hour/Minute, nil Days leaves recurrence, nil FadeSeconds leaves fades.
type AutomationEdit struct {
	Hour, Minute int
	HasTime      bool
	Days         []string
	FadeSeconds  *int
}

// applyAutomationEdit merges an edit into a raw configuration object (pure, tested).
// It touches only when/when_extended time+days and fade durations; where/what,
// randomization, transitions and end states pass through untouched. Shapes without
// a matching block (e.g. time edit on a switch binding) are errors, never silent.
func applyAutomationEdit(raw json.RawMessage, edit AutomationEdit) (map[string]any, error) {
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode automation configuration: %w", err)
	}
	when, hasWhen := cfg["when"].(map[string]any)
	whenExt, hasWhenExt := cfg["when_extended"].(map[string]any)

	if edit.HasTime {
		if edit.Hour < 0 || edit.Hour > 23 || edit.Minute < 0 || edit.Minute > 59 {
			return nil, fmt.Errorf("invalid time %02d:%02d", edit.Hour, edit.Minute)
		}
		t := map[string]any{"hour": float64(edit.Hour), "minute": float64(edit.Minute), "second": 0}
		switch {
		case hasWhen:
			when["time_point"] = map[string]any{"time": t, "type": "time"}
		case hasWhenExt:
			if start, ok := whenExt["start_at"].(map[string]any); ok {
				start["time_point"] = map[string]any{"time": t, "type": "time"}
			} else {
				whenExt["start_at"] = map[string]any{"time_point": map[string]any{"time": t, "type": "time"}}
			}
		default:
			return nil, fmt.Errorf("automation has no schedule block to set time on")
		}
	}

	if edit.Days != nil {
		switch {
		case hasWhen:
			when["recurrence_days"] = edit.Days
		case hasWhenExt:
			whenExt["recurrence_days"] = edit.Days
		default:
			return nil, fmt.Errorf("automation has no schedule block to set days on")
		}
	}

	if edit.FadeSeconds != nil {
		if *edit.FadeSeconds < 0 {
			return nil, fmt.Errorf("negative fade duration")
		}
		fade := map[string]any{"seconds": float64(*edit.FadeSeconds)}
		switch {
		case cfg["fade_in_duration"] != nil:
			cfg["fade_in_duration"] = fade
		case cfg["fade_out_duration"] != nil:
			cfg["fade_out_duration"] = fade
		default:
			return nil, fmt.Errorf("automation has no fade duration to set")
		}
	}

	return cfg, nil
}

// ParseFadeText is the screens-facing form of parseFadeText ("30m"→1800, ""=unchanged).
func ParseFadeText(s string) (*int, error) { return parseFadeText(s) }

// ParseTimeText is the screens-facing form of parseTimeText ("06:30", ""=unchanged).
func ParseTimeText(s string) (hour, minute int, changed bool, err error) {
	return parseTimeText(s)
}

// ApplyAutomationEdit is the app-facing form of applyAutomationEdit.
func ApplyAutomationEdit(raw json.RawMessage, edit AutomationEdit) (map[string]any, error) {
	return applyAutomationEdit(raw, edit)
}

// SetAutomationConfig writes a modified configuration object (partial PUT).
// Shape verified live: partial {"configuration"} PUT returns 200 and applies;
// callers build the object with applyAutomationEdit on the model's raw Config.
func (b *HueBridge) SetAutomationConfig(ctx context.Context, id string, config map[string]any) (err error) {
	payload, err := json.Marshal(map[string]any{"configuration": config})
	if err != nil {
		return fmt.Errorf("failed to encode automation configuration: %w", err)
	}
	resp, err := b.doRequest(ctx, "PUT", "/clip/v2/resource/behavior_instance/"+id, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to update automation: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close response body: %w", cerr)
		}
	}()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return fmt.Errorf("failed to decode automation update response: %w", err)
	}
	if len(apiResp.Errors) > 0 {
		return fmt.Errorf("API error: %s", apiResp.Errors[0].Description)
	}
	return nil
}

// summarizeConfigMap re-derives Schedule/Fade display strings from a modified
// configuration map (demo bridge only: the real bridge returns fresh truth via
// refetch). Mirrors toModel's derivation over untyped maps.
// anyMap / anyInt decode untyped JSON maps with zero-value defaults.
func anyMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func anyInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

func summarizeConfigMap(cfg map[string]any) (schedule, fade string) {
	clockOf := func(tp map[string]any) (clockTime, bool) {
		tm, ok := tp["time"].(map[string]any)
		if !ok {
			return clockTime{}, false
		}
		return clockTime{Hour: anyInt(tm["hour"]), Minute: anyInt(tm["minute"])}, true
	}
	daysOf := func(m map[string]any) string {
		var days []string
		if arr, ok := m["recurrence_days"].([]any); ok {
			for _, d := range arr {
				if s, ok := d.(string); ok {
					days = append(days, s)
				}
			}
		}
		return summarizeDays(days)
	}
	join := func(parts ...string) string {
		var nonEmpty []string
		for _, p := range parts {
			if p != "" {
				nonEmpty = append(nonEmpty, p)
			}
		}
		return strings.Join(nonEmpty, " ")
	}
	if w := anyMap(cfg["when"]); w != nil {
		s := ""
		if tp, ok := w["time_point"].(map[string]any); ok {
			if c, ok := clockOf(tp); ok {
				s = fmtClock(c)
			}
		}
		schedule = join(s, daysOf(w))
	} else if x := anyMap(cfg["when_extended"]); x != nil {
		var parts []string
		if st, ok := x["start_at"].(map[string]any); ok {
			if tp, ok := st["time_point"].(map[string]any); ok {
				if c, ok := clockOf(tp); ok {
					parts = append(parts, "from "+fmtClock(c))
				}
			}
		}
		if en, ok := x["end_at"].(map[string]any); ok {
			if tp, ok := en["time_point"].(map[string]any); ok {
				if c, ok := clockOf(tp); ok {
					parts = append(parts, "until "+fmtClock(c))
				}
			}
		}
		schedule = join(join(parts...), daysOf(x))
		if r, ok := x["randomization"].(map[string]any); ok {
			if d := fmtDuration(anyInt(r["seconds"])); d != "" {
				schedule += " ±" + d
			}
		}
	}
	if fi := anyMap(cfg["fade_in_duration"]); fi != nil {
		if d := fmtDuration(anyInt(fi["seconds"])); d != "" {
			fade = d + " fade-in"
		}
	} else if fo := anyMap(cfg["fade_out_duration"]); fo != nil {
		if d := fmtDuration(anyInt(fo["seconds"])); d != "" {
			fade = d + " fade-out"
		}
	}
	return schedule, fade
}

// maskWeekdays converts a recurrence-day list to a Mon..Sun mask for the form.
func maskWeekdays(days []string) (mask [7]bool) {
	set := map[string]bool{}
	for _, d := range days {
		set[strings.ToLower(d)] = true
	}
	for i, d := range weekdayOrder {
		mask[i] = set[d]
	}
	return mask
}

// WeekdaysFromMask converts a Mon..Sun form mask back to bridge day names.
func WeekdaysFromMask(mask [7]bool) []string {
	var days []string
	for i, d := range weekdayOrder {
		if mask[i] {
			days = append(days, d)
		}
	}
	return days
}

// EditableSchedule extracts edit-form seed values from a raw configuration.
// ok=false when nothing is editable (e.g. switch bindings). endNote reports a
// read-only end bound ("until 22:00") so start-time edits stay honest.
func EditableSchedule(config json.RawMessage) (timeStr string, days [7]bool, fade, endNote string, ok bool) {
	var cfg map[string]any
	if err := json.Unmarshal(config, &cfg); err != nil {
		return "", [7]bool{}, "", "", false
	}
	strsOf := func(v any) []string {
		var out []string
		if arr, ok := v.([]any); ok {
			for _, d := range arr {
				if s, ok := d.(string); ok {
					out = append(out, s)
				}
			}
		}
		return out
	}
	clockStr := func(tp map[string]any) string {
		tm, ok := tp["time"].(map[string]any)
		if !ok {
			return ""
		}
		return fmt.Sprintf("%02d:%02d", anyInt(tm["hour"]), anyInt(tm["minute"]))
	}
	if w := anyMap(cfg["when"]); w != nil {
		if tp, ok := w["time_point"].(map[string]any); ok {
			timeStr = clockStr(tp)
		}
		return timeStr, maskWeekdays(strsOf(w["recurrence_days"])), fadeTextOf(cfg), "", timeStr != ""
	}
	if x := anyMap(cfg["when_extended"]); x != nil {
		if st, ok := x["start_at"].(map[string]any); ok {
			if tp, ok := st["time_point"].(map[string]any); ok {
				timeStr = clockStr(tp)
			}
		}
		if en, ok := x["end_at"].(map[string]any); ok {
			if tp, ok := en["time_point"].(map[string]any); ok {
				if s := clockStr(tp); s != "" {
					endNote = "until " + s
				}
			}
		}
		return timeStr, maskWeekdays(strsOf(x["recurrence_days"])), fadeTextOf(cfg), endNote, true
	}
	return "", [7]bool{}, "", "", false
}

func fadeTextOf(cfg map[string]any) string {
	if fi := anyMap(cfg["fade_in_duration"]); fi != nil {
		if d := fmtDuration(anyInt(fi["seconds"])); d != "" {
			return d
		}
	}
	if fo := anyMap(cfg["fade_out_duration"]); fo != nil {
		if d := fmtDuration(anyInt(fo["seconds"])); d != "" {
			return d
		}
	}
	return ""
}

// parseFadeText parses durations like "30m", "1h", "45s" ("" = unchanged).
func parseFadeText(s string) (*int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if len(s) < 2 {
		return nil, fmt.Errorf("bad duration %q: use 30m, 1h, 45s", s)
	}
	n, err := strconv.Atoi(s[:len(s)-1])
	if err != nil || n < 0 {
		return nil, fmt.Errorf("bad duration %q: use 30m, 1h, 45s", s)
	}
	switch s[len(s)-1] {
	case 'm':
		n *= 60
	case 'h':
		n *= 3600
	case 's':
	default:
		return nil, fmt.Errorf("bad duration %q: use 30m, 1h, 45s", s)
	}
	return &n, nil
}

// parseTimeText parses "HH:MM" ("" = unchanged).
func parseTimeText(s string) (hour, minute int, changed bool, err error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, 0, false, nil
	}
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, 0, false, fmt.Errorf("bad time %q: use HH:MM", s)
	}
	h, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	m, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false, fmt.Errorf("bad time %q: use HH:MM", s)
	}
	return h, m, true, nil
}

// SetAutomationConfig applies a modified configuration to a demo automation
// (fixture state only; display strings re-derived like the bridge would return).
func (d *DemoBridge) SetAutomationConfig(ctx context.Context, id string, config map[string]any) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, a := range d.automations {
		if a.ID == id {
			if raw, err := json.Marshal(config); err == nil {
				a.Config = raw
			}
			if s, f := summarizeConfigMap(config); s != "" || f != "" {
				if s != "" {
					a.Schedule = s
				}
				if f != "" {
					a.Fade = f
				}
			}
		}
	}
	return nil
}

// CreateAutomationRequest carries the minimal fields for a new disabled timer.
// ScriptID must come from a sibling timer on the same bridge (see model field);
// scene/room targeting is room-scoped by design (v1 creates scene timers only).
type CreateAutomationRequest struct {
	Name, RoomID, SceneID string
	Hour, Minute          int
	Days                  []string
	ScriptID              string
}

// CreateAutomation posts a new DISABLED scene timer (always disabled: the user
// inspects then enables it explicitly with space). Proven live 2026-09-12:
// 201 + appears in list; originals untouched.
func (b *HueBridge) CreateAutomation(ctx context.Context, req CreateAutomationRequest) (id string, err error) {
	body := map[string]any{
		"metadata":  map[string]any{"name": req.Name},
		"script_id": req.ScriptID,
		"enabled":   false,
		"configuration": map[string]any{
			"when_extended": map[string]any{
				"start_at": map[string]any{
					"time_point": map[string]any{
						"time": map[string]any{"hour": req.Hour, "minute": req.Minute, "second": 0},
						"type": "time",
					},
				},
				"recurrence_days": req.Days,
			},
			"what": []any{map[string]any{
				"group":  map[string]any{"rid": req.RoomID, "rtype": "room"},
				"recall": map[string]any{"rid": req.SceneID, "rtype": "scene"},
			}},
			"where": []any{map[string]any{
				"group": map[string]any{"rid": req.RoomID, "rtype": "room"},
			}},
		},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("failed to encode new automation: %w", err)
	}
	resp, err := b.doRequest(ctx, "POST", "/clip/v2/resource/behavior_instance", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("failed to create automation: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close response body: %w", cerr)
		}
	}()

	var created struct {
		Data []struct {
			Rid string `json:"rid"`
		} `json:"data"`
		Errors []struct {
			Description string `json:"description"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return "", fmt.Errorf("failed to decode create response: %w", err)
	}
	if len(created.Errors) > 0 {
		return "", fmt.Errorf("API error: %s", created.Errors[0].Description)
	}
	if len(created.Data) == 0 || created.Data[0].Rid == "" {
		return "", fmt.Errorf("bridge returned no resource ID for new automation")
	}
	return created.Data[0].Rid, nil
}

// DeleteAutomation removes one automation by ID. Standing rule (user, 2026-09-12):
// DELETE only ever targets instances WE created (probes, or TUI-created timers).
func (b *HueBridge) DeleteAutomation(ctx context.Context, id string) (err error) {
	resp, err := b.doRequest(ctx, "DELETE", "/clip/v2/resource/behavior_instance/"+id, nil)
	if err != nil {
		return fmt.Errorf("failed to delete automation: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("failed to close response body: %w", cerr)
		}
	}()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return fmt.Errorf("failed to decode delete response: %w", err)
	}
	if len(apiResp.Errors) > 0 {
		return fmt.Errorf("API error: %s", apiResp.Errors[0].Description)
	}
	return nil
}

// demoAutoSeq mints demo resource IDs (never collides: fixture IDs are fixed strings).
var demoAutoSeq = 100

// CreateAutomation appends a disabled demo timer (with a real-shaped Config so
// the edit form works on demo-created timers exactly like live ones).
func (d *DemoBridge) CreateAutomation(ctx context.Context, req CreateAutomationRequest) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	demoAutoSeq++
	cfg := map[string]any{
		"when_extended": map[string]any{
			"start_at": map[string]any{"time_point": map[string]any{
				"time": map[string]any{"hour": req.Hour, "minute": req.Minute, "second": 0}, "type": "time"}},
			"recurrence_days": req.Days,
		},
		"what": []any{map[string]any{
			"group":  map[string]any{"rid": req.RoomID, "rtype": "room"},
			"recall": map[string]any{"rid": req.SceneID, "rtype": "scene"}}},
		"where": []any{map[string]any{
			"group": map[string]any{"rid": req.RoomID, "rtype": "room"}}},
	}
	raw, _ := json.Marshal(cfg)
	a := &models.Automation{
		ID:       fmt.Sprintf("auto-demo-%d", demoAutoSeq),
		Name:     req.Name,
		Config:   raw,
		Kind:     "Scene timer",
		RoomID:   req.RoomID,
		Enabled:  false,
		Status:   "disabled",
		Schedule: joinNonEmpty("from "+fmt.Sprintf("%02d:%02d", req.Hour, req.Minute), summarizeDays(req.Days)),
	}
	for _, r := range d.rooms {
		if r.ID == req.RoomID {
			a.RoomName = r.Name
			break
		}
	}
	d.automations = append(d.automations, a)
	return a.ID, nil
}

// DeleteAutomation removes a demo automation by ID.
func (d *DemoBridge) DeleteAutomation(ctx context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	kept := d.automations[:0]
	for _, a := range d.automations {
		if a.ID != id {
			kept = append(kept, a)
		}
	}
	d.automations = kept
	return nil
}

func joinNonEmpty(parts ...string) string {
	var nonEmpty []string
	for _, p := range parts {
		if p != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return strings.Join(nonEmpty, " ")
}
