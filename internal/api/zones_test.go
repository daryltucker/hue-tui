package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const zoneFixture = `[{
	"id": "zone-1",
	"metadata": {"name": "Downstairs", "archetype": "other"},
	"children": [{"rid": "dev-1", "rtype": "device"}, {"rid": "dev-2", "rtype": "device"}],
	"services": [{"rid": "grouped-1", "rtype": "grouped_light"}]
}]`

func TestGetZones_RoundTrip(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/clip/v2/resource/zone" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": ` + zoneFixture + `}`))
	}))
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	got, err := bridge.GetZones(context.Background())
	if err != nil {
		t.Fatalf("GetZones failed: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 zone, got %d", len(got))
	}
	z := got[0]
	if z.Kind != "zone" || z.Name != "Downstairs" {
		t.Errorf("unexpected zone: %+v", z)
	}
	if z.GroupedLightID != "grouped-1" {
		t.Errorf("missing grouped light: %+v", z)
	}
	if len(z.DeviceIDs) != 2 || z.DeviceIDs[0] != "dev-1" {
		t.Errorf("device IDs wrong: %v", z.DeviceIDs)
	}
}

func TestGetZones_Empty(t *testing.T) {
	srv := serveAutomations(`{"data": []}`)
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	got, err := bridge.GetZones(context.Background())
	if err != nil {
		t.Fatalf("GetZones failed: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected no zones, got %d", len(got))
	}
}

func TestDemoBridge_GetZones(t *testing.T) {
	d := NewDemoBridge()
	got, err := d.GetZones(context.Background())
	if err != nil {
		t.Fatalf("demo GetZones failed: %v", err)
	}
	if len(got) != 1 || got[0].Kind != "zone" {
		t.Fatalf("expected 1 demo zone, got %+v", got)
	}
	if len(got[0].Lights) != 2 {
		t.Fatalf("expected 2 shared lights, got %d", len(got[0].Lights))
	}
	// Shared pointers: toggling through the zone hits the same light object.
	got[0].Lights[0].On = !got[0].Lights[0].On
}
