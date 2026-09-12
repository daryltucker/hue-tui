package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/angristan/hue-tui/internal/models"
)

// Redacted-shape fixture: wake-up with fade + recurrence, and a disabled timer.
// RIDs/names are invented — no bridge data is committed anywhere.
const automationsFixture = `[
	{
		"id": "auto-1",
		"metadata": {"name": "Weekday"},
		"enabled": true,
		"status": "running",
		"configuration": {
			"fade_in_duration": {"seconds": 1800},
			"when": {
				"recurrence_days": ["monday","tuesday","wednesday","thursday","friday"],
				"time_point": {"time": {"hour": 6, "minute": 0, "second": 0}, "type": "time"}
			},
			"where": [{"group": {"rid": "room-1", "rtype": "room"}}]
		}
	},
	{
		"id": "auto-2",
		"metadata": {"name": "Water"},
		"enabled": false,
		"status": "disabled",
		"configuration": {
			"what": [{"group": {"rid": "room-2", "rtype": "room"}, "recall": {"rid": "scene-9", "rtype": "scene"}}],
			"when_extended": {
				"recurrence_days": ["saturday","sunday"],
				"start_at": {"time_point": {"time": {"hour": 12, "minute": 0, "second": 0}, "type": "time"}},
				"randomization": {"seconds": 3600}
			},
			"where": [{"group": {"rid": "room-2", "rtype": "room"}}]
		}
	},
	{
		"id": "auto-3",
		"metadata": {"name": "Tap switch"},
		"enabled": true,
		"status": "running",
		"configuration": {
			"buttons": {"b1": {}, "b2": {}},
			"where": [{"group": {"rid": "room-1", "rtype": "room"}}]
		}
	}
]`

func TestParseAutomations(t *testing.T) {
	got, err := parseAutomations(json.RawMessage(automationsFixture))
	if err != nil {
		t.Fatalf("parseAutomations failed: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("Expected 3 automations, got %d", len(got))
	}

	wake := got[0]
	if wake.Kind != "Wake-up" {
		t.Errorf("Expected Kind Wake-up, got %s", wake.Kind)
	}
	if wake.Schedule != "06:00 Weekdays" {
		t.Errorf("Expected schedule '06:00 Weekdays', got %q", wake.Schedule)
	}
	if wake.Fade != "30m fade-in" {
		t.Errorf("Expected fade '30m fade-in', got %q", wake.Fade)
	}
	if wake.RoomID != "room-1" || !wake.Enabled {
		t.Errorf("Unexpected room/enabled: %+v", wake)
	}

	timer := got[1]
	if timer.Kind != "Scene timer" {
		t.Errorf("Expected Kind Scene timer, got %s", timer.Kind)
	}
	if timer.Enabled {
		t.Errorf("Expected disabled timer")
	}
	if !strings.Contains(timer.Schedule, "12:00") || !strings.Contains(timer.Schedule, "±1h") {
		t.Errorf("Expected schedule with 12:00 and ±1h, got %q", timer.Schedule)
	}

	sw := got[2]
	if sw.Kind != "Switch" || sw.ButtonCount != 2 {
		t.Errorf("Expected Switch with 2 buttons, got %+v", sw)
	}
}

func TestSummarizeDays(t *testing.T) {
	cases := map[string][]string{
		"Daily":    {"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"},
		"Weekdays": {"monday", "tuesday", "wednesday", "thursday", "friday"},
		"Weekends": {"saturday", "sunday"},
		"":         {},
	}
	for want, days := range cases {
		if got := summarizeDays(days); got != want {
			t.Errorf("summarizeDays(%v) = %q, want %q", days, got, want)
		}
	}
	if got := summarizeDays([]string{"monday", "wednesday"}); got != "Mon Wed" {
		t.Errorf("summarizeDays custom = %q, want 'Mon Wed'", got)
	}
}

func serveAutomations(body string) *httptest.Server {
	return httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
}

func TestGetAutomations_RoundTrip(t *testing.T) {
	srv := serveAutomations(`{"data": ` + automationsFixture + `}`)
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "test-key", "test-id")
	got, err := bridge.GetAutomations(context.Background())
	if err != nil {
		t.Fatalf("GetAutomations failed: %v", err)
	}
	if len(got) != 3 || got[0].Name != "Weekday" {
		t.Errorf("Unexpected result: %+v", got)
	}
}

func TestGetAutomations_APIError(t *testing.T) {
	srv := serveAutomations(`{"errors": [{"description": "unauthorized"}]}`)
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "bad-key", "test-id")
	if _, err := bridge.GetAutomations(context.Background()); err == nil {
		t.Errorf("Expected API error, got nil")
	}
}

func TestDemoBridge_GetAutomations(t *testing.T) {
	d := NewDemoBridge()
	got, err := d.GetAutomations(context.Background())
	if err != nil {
		t.Fatalf("Demo GetAutomations failed: %v", err)
	}
	if len(got) == 0 {
		t.Fatalf("Expected demo automations, got none")
	}
	// Mutating the result must not corrupt the fixture.
	got[0].Name = "MUTATED"
	again, _ := d.GetAutomations(context.Background())
	if again[0].Name == "MUTATED" {
		t.Errorf("Demo automations are shared, expected copies")
	}
}

func TestSetAutomationEnabled_RoundTrip(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]bool
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": [{"id": "auto-9"}]}`))
	}))
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	if err := bridge.SetAutomationEnabled(context.Background(), "auto-9", true); err != nil {
		t.Fatalf("SetAutomationEnabled failed: %v", err)
	}
	if gotMethod != "PUT" || gotPath != "/clip/v2/resource/behavior_instance/auto-9" {
		t.Errorf("unexpected request: %s %s", gotMethod, gotPath)
	}
	if !gotBody["enabled"] {
		t.Errorf("expected enabled=true body, got %v", gotBody)
	}
}

func TestSetAutomationEnabled_APIError(t *testing.T) {
	srv := serveAutomations(`{"errors": [{"description": "nope"}]}`)
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	if err := bridge.SetAutomationEnabled(context.Background(), "x", false); err == nil {
		t.Errorf("expected API error, got nil")
	}
}

func TestDemoBridge_ToggleAutomation(t *testing.T) {
	d := NewDemoBridge()
	before, _ := d.GetAutomations(context.Background())
	target := ""
	for _, a := range before {
		if !a.Enabled {
			target = a.ID
		}
	}
	if target == "" {
		t.Fatalf("expected a disabled demo automation")
	}
	if err := d.SetAutomationEnabled(context.Background(), target, true); err != nil {
		t.Fatalf("toggle failed: %v", err)
	}
	after, _ := d.GetAutomations(context.Background())
	for _, a := range after {
		if a.ID == target && (!a.Enabled || a.Status != "running") {
			t.Errorf("toggle did not persist: %+v", a)
		}
	}
}

func demoConfig(t *testing.T, id string) json.RawMessage {
	t.Helper()
	got, err := parseAutomations(json.RawMessage(automationsFixture))
	if err != nil {
		t.Fatalf("parseAutomations failed: %v", err)
	}
	for _, a := range got {
		if a.ID == id {
			return a.Config
		}
	}
	t.Fatalf("fixture missing %s", id)
	return nil
}

func TestApplyAutomationEdit_WhenShape(t *testing.T) {
	fade := 3600
	out, err := applyAutomationEdit(demoConfig(t, "auto-1"), AutomationEdit{
		Hour: 7, Minute: 30, HasTime: true,
		Days: []string{"saturday"}, FadeSeconds: &fade,
	})
	if err != nil {
		t.Fatalf("applyAutomationEdit failed: %v", err)
	}
	when := out["when"].(map[string]any)
	tp := when["time_point"].(map[string]any)["time"].(map[string]any)
	if tp["hour"] != 7.0 || tp["minute"] != 30.0 {
		t.Errorf("time not applied: %v", tp)
	}
	if days := when["recurrence_days"].([]string); len(days) != 1 || days[0] != "saturday" {
		t.Errorf("days not applied: %v", when["recurrence_days"])
	}
	if fi := out["fade_in_duration"].(map[string]any)["seconds"]; fi != 3600.0 {
		t.Errorf("fade not applied: %v", out["fade_in_duration"])
	}
	// Untouched: room binding survives.
	where := out["where"].([]any)[0].(map[string]any)["group"].(map[string]any)
	if where["rid"] != "room-1" {
		t.Errorf("where clobbered: %v", where)
	}
}

func TestApplyAutomationEdit_WhenExtendedPreserves(t *testing.T) {
	out, err := applyAutomationEdit(demoConfig(t, "auto-2"), AutomationEdit{
		Days: []string{"monday", "tuesday"},
	})
	if err != nil {
		t.Fatalf("applyAutomationEdit failed: %v", err)
	}
	x := out["when_extended"].(map[string]any)
	start := x["start_at"].(map[string]any)["time_point"].(map[string]any)["time"].(map[string]any)
	if start["hour"] != 12.0 {
		t.Errorf("start time should be untouched, got %v", start)
	}
	if _, ok := x["randomization"]; !ok {
		t.Errorf("randomization should be preserved")
	}
	if _, ok := out["what"]; !ok {
		t.Errorf("scene recall should be preserved")
	}
}

func TestApplyAutomationEdit_Errors(t *testing.T) {
	if _, err := applyAutomationEdit(demoConfig(t, "auto-1"), AutomationEdit{Hour: 25, HasTime: true}); err == nil {
		t.Errorf("expected invalid-hour error")
	}
	if _, err := applyAutomationEdit(demoConfig(t, "auto-3"), AutomationEdit{Hour: 6, HasTime: true}); err == nil {
		t.Errorf("expected no-schedule-block error for switch binding")
	}
	if _, err := applyAutomationEdit(demoConfig(t, "auto-2"), AutomationEdit{FadeSeconds: intPtr(60)}); err == nil {
		t.Errorf("expected no-fade error for fadeless timer")
	}
}

func intPtr(n int) *int { return &n }

func TestSetAutomationConfig_RoundTrip(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": [{"id": "auto-1"}]}`))
	}))
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	cfg, err := applyAutomationEdit(demoConfig(t, "auto-1"), AutomationEdit{Hour: 7, HasTime: true})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if err := bridge.SetAutomationConfig(context.Background(), "auto-1", cfg); err != nil {
		t.Fatalf("SetAutomationConfig failed: %v", err)
	}
	if gotMethod != "PUT" || gotPath != "/clip/v2/resource/behavior_instance/auto-1" {
		t.Errorf("unexpected request: %s %s", gotMethod, gotPath)
	}
	when := gotBody["configuration"].(map[string]any)["when"].(map[string]any)
	tp := when["time_point"].(map[string]any)["time"].(map[string]any)
	if tp["hour"] != 7.0 {
		t.Errorf("edited time missing from PUT body: %v", gotBody)
	}
}

func TestEditableSchedule_WhenShape(t *testing.T) {
	timeStr, days, fade, endNote, ok := EditableSchedule(demoConfig(t, "auto-1"))
	if !ok {
		t.Fatalf("expected editable wake-up")
	}
	if timeStr != "06:00" {
		t.Errorf("expected 06:00, got %q", timeStr)
	}
	for i, want := range []bool{true, true, true, true, true, false, false} {
		if days[i] != want {
			t.Errorf("day mask wrong: %v", days)
			break
		}
	}
	if fade != "30m" {
		t.Errorf("expected 30m fade, got %q", fade)
	}
	if endNote != "" {
		t.Errorf("expected no end note, got %q", endNote)
	}
}

func TestEditableSchedule_SwitchNotEditable(t *testing.T) {
	if _, _, _, _, ok := EditableSchedule(demoConfig(t, "auto-3")); ok {
		t.Errorf("switch binding must not be editable")
	}
}

func TestWeekdaysFromMask_RoundTrip(t *testing.T) {
	var mask [7]bool
	mask[0], mask[6] = true, true
	if got := WeekdaysFromMask(mask); len(got) != 2 || got[0] != "monday" || got[1] != "sunday" {
		t.Errorf("unexpected days: %v", got)
	}
}

func TestParseFadeText(t *testing.T) {
	for in, want := range map[string]int{"30m": 1800, "1h": 3600, "45s": 45, " 2h ": 7200} {
		got, err := parseFadeText(in)
		if err != nil || got == nil || *got != want {
			t.Errorf("parseFadeText(%q) = %v, %v; want %d", in, got, err, want)
		}
	}
	if got, err := parseFadeText(""); err != nil || got != nil {
		t.Errorf("empty must mean unchanged, got %v, %v", got, err)
	}
	for _, bad := range []string{"x", "10", "1d", "-5m", "25:00"} {
		if _, err := parseFadeText(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestParseTimeText(t *testing.T) {
	h, m, changed, err := parseTimeText("06:30")
	if err != nil || !changed || h != 6 || m != 30 {
		t.Errorf("parseTimeText failed: %d:%d %v %v", h, m, changed, err)
	}
	if _, _, changed, err := parseTimeText(""); err != nil || changed {
		t.Errorf("empty must mean unchanged")
	}
	for _, bad := range []string{"6", "24:00", "06:60", "nope", "6:30:00"} {
		if _, _, _, err := parseTimeText(bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestDemoBridge_EditConfig(t *testing.T) {
	d := NewDemoBridge()
	cfg, err := applyAutomationEdit(mustDemoConfig(t, d, "auto-water"), AutomationEdit{Hour: 9, HasTime: true})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if err := d.SetAutomationConfig(context.Background(), "auto-water", cfg); err != nil {
		t.Fatalf("demo edit failed: %v", err)
	}
	after, _ := d.GetAutomations(context.Background())
	for _, a := range after {
		if a.ID == "auto-water" && a.Schedule != "from 09:00 Weekends ±1h" {
			t.Errorf("demo schedule not refreshed: %q", a.Schedule)
		}
	}
}

func TestCreateAutomation_RoundTrip(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]any
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": [{"rid": "new-1", "rtype": "behavior_instance"}]}`))
	}))
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	id, err := bridge.CreateAutomation(context.Background(), CreateAutomationRequest{
		Name: "Probe", RoomID: "room-1", SceneID: "scene-1",
		Hour: 7, Minute: 30, Days: []string{"monday"}, ScriptID: "script-timer",
	})
	if err != nil {
		t.Fatalf("CreateAutomation failed: %v", err)
	}
	if id != "new-1" {
		t.Errorf("expected rid new-1, got %q", id)
	}
	if gotMethod != "POST" || gotPath != "/clip/v2/resource/behavior_instance" {
		t.Errorf("unexpected request: %s %s", gotMethod, gotPath)
	}
	if gotBody["enabled"] != false {
		t.Errorf("must create disabled, got %v", gotBody["enabled"])
	}
	if gotBody["script_id"] != "script-timer" {
		t.Errorf("script_id not passed through: %v", gotBody["script_id"])
	}
	cfg := gotBody["configuration"].(map[string]any)
	when := cfg["when_extended"].(map[string]any)
	start := when["start_at"].(map[string]any)["time_point"].(map[string]any)["time"].(map[string]any)
	if start["hour"] != 7.0 || start["minute"] != 30.0 {
		t.Errorf("start time wrong: %v", start)
	}
}

func TestDeleteAutomation_RoundTrip(t *testing.T) {
	var gotMethod, gotPath string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": [{"rid": "gone"}]}`))
	}))
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	if err := bridge.DeleteAutomation(context.Background(), "gone"); err != nil {
		t.Fatalf("DeleteAutomation failed: %v", err)
	}
	if gotMethod != "DELETE" || gotPath != "/clip/v2/resource/behavior_instance/gone" {
		t.Errorf("unexpected request: %s %s", gotMethod, gotPath)
	}
}

func TestDemoBridge_CreateDeleteAutomation(t *testing.T) {
	d := NewDemoBridge()
	id, err := d.CreateAutomation(context.Background(), CreateAutomationRequest{
		Name: "Tape", RoomID: "room-bedroom", SceneID: "scene-1",
		Hour: 3, Minute: 0, Days: []string{"monday"}, ScriptID: "s",
	})
	if err != nil {
		t.Fatalf("demo create failed: %v", err)
	}
	found := false
	for _, a := range mustListAutomations(t, d) {
		if a.ID == id {
			found = true
			if a.Enabled || a.Kind != "Scene timer" {
				t.Errorf("must create disabled timer, got %+v", a)
			}
			if _, _, _, _, ok := EditableSchedule(a.Config); !ok {
				t.Errorf("demo-created timer must be editable")
			}
		}
	}
	if !found {
		t.Fatalf("created automation missing from list")
	}
	if err := d.DeleteAutomation(context.Background(), id); err != nil {
		t.Fatalf("demo delete failed: %v", err)
	}
	for _, a := range mustListAutomations(t, d) {
		if a.ID == id {
			t.Fatalf("deleted automation still listed")
		}
	}
}

func mustListAutomations(t *testing.T, d *DemoBridge) []*models.Automation {
	t.Helper()
	got, err := d.GetAutomations(context.Background())
	if err != nil {
		t.Fatalf("GetAutomations failed: %v", err)
	}
	return got
}

func mustDemoConfig(t *testing.T, d *DemoBridge, id string) json.RawMessage {
	t.Helper()
	got, err := d.GetAutomations(context.Background())
	if err != nil {
		t.Fatalf("GetAutomations failed: %v", err)
	}
	for _, a := range got {
		if a.ID == id {
			return a.Config
		}
	}
	t.Fatalf("demo missing %s", id)
	return nil
}
