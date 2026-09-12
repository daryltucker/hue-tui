package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSummarizeBinding(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`{"on_short_release": {"action": "all_off"}}`, "all_off"},
		{`{"on_short_release": {"scene_cycle_extended": {"slots": []}}}`, "scene_cycle"},
		{`{"on_short_release": {"time_based_extended": {}}}`, "time_based"},
		{`{"on_short_release": {"recall_single_extended": {}}}`, "recall"},
		{`{"on_short_release": {"mystery_future_kind": {}}}`, "mystery_future_kind"},
		{`{}`, "—"},
	}
	for _, tc := range cases {
		var slot map[string]json.RawMessage
		if err := json.Unmarshal([]byte(tc.in), &slot); err != nil {
			t.Fatalf("bad fixture: %v", err)
		}
		if got := summarizeBinding(slot); got != tc.want {
			t.Errorf("summarizeBinding(%s) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestAgeShort(t *testing.T) {
	now := time.Date(2026, 9, 12, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"nope", ""},
		{"2026-09-12T11:59:30Z", "now"},
		{"2026-09-12T11:30:00Z", "30m"},
		{"2026-09-12T09:00:00Z", "3h"},
		{"2026-09-09T12:00:00Z", "3d"},
	}
	for _, tc := range cases {
		if got := ageShort(tc.in, now); got != tc.want {
			t.Errorf("ageShort(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// serveClip serves canned CLIP resources: device list, behavior list, button details.
func serveClip(t *testing.T) *httptest.Server {
	t.Helper()
	buttons := map[string]string{
		"btn-1": `{"id": "btn-1", "metadata": {"name": "b1"}, "button": {"last_event": "short_release", "button_report": {"updated": "2020-01-01T00:00:00Z", "event": "short_release"}}}`,
		"btn-2": `{"id": "btn-2", "metadata": {"name": "b2"}, "button": {"last_event": "", "button_report": {"updated": "", "event": ""}}}`,
	}
	return httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body string
		switch {
		case r.URL.Path == "/clip/v2/resource/device":
			body = `{"data": [
				{"id": "dev-tap", "metadata": {"name": "Tap"}, "services": [
					{"rid": "btn-1", "rtype": "button"}, {"rid": "btn-2", "rtype": "button"}]},
				{"id": "dev-lamp", "metadata": {"name": "Lamp"}, "services": [
					{"rid": "light-1", "rtype": "light"}]}
			]}`
		case r.URL.Path == "/clip/v2/resource/behavior_instance":
			body = `{"data": [{
				"id": "bi-1", "metadata": {"name": "Tap"}, "enabled": true, "status": "running",
				"configuration": {"buttons": {"btn-1": {"on_short_release": {"action": "all_off"}}}}
			}]}`
		case strings.HasPrefix(r.URL.Path, "/clip/v2/resource/button/"):
			body = `{"data": ` + buttons[strings.TrimPrefix(r.URL.Path, "/clip/v2/resource/button/")] + `}`
		default:
			w.WriteHeader(404)
			body = `{"errors": [{"description": "not found"}]}`
		}
		_, _ = w.Write([]byte(body))
	}))
}

func TestGetControls_RoundTrip(t *testing.T) {
	srv := serveClip(t)
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	got, err := bridge.GetControls(context.Background())
	if err != nil {
		t.Fatalf("GetControls failed: %v", err)
	}
	if len(got) != 1 || got[0].Name != "Tap" {
		t.Fatalf("expected 1 tap switch, got %+v", got)
	}
	btns := got[0].Buttons
	if len(btns) != 2 {
		t.Fatalf("expected 2 buttons, got %d", len(btns))
	}
	if btns[0].Index != 1 || btns[0].Binding != "all_off" || btns[0].LastEvent != "short_release" {
		t.Errorf("button 1 wrong: %+v", btns[0])
	}
	if btns[0].Age == "" {
		t.Errorf("expected age on button 1")
	}
	if btns[1].Binding != "—" || btns[1].LastEvent != "" || btns[1].Age != "" {
		t.Errorf("button 2 should be blank: %+v", btns[1])
	}
}

func TestDemoBridge_GetControls(t *testing.T) {
	d := NewDemoBridge()
	got, err := d.GetControls(context.Background())
	if err != nil {
		t.Fatalf("demo GetControls failed: %v", err)
	}
	if len(got) != 2 || len(got[0].Buttons) != 4 {
		t.Fatalf("expected 2x4 demo controls, got %d devices", len(got))
	}
	got[0].Buttons[0].Binding = "MUTATED"
	again, _ := d.GetControls(context.Background())
	if again[0].Buttons[0].Binding == "MUTATED" {
		t.Errorf("demo controls are shared, expected copies")
	}
}
