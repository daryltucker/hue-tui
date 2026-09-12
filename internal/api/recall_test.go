package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRecallSceneActions(t *testing.T) {
	var gotBody string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotBody, _ = body["recall"].(map[string]any)["action"].(string)
		if gotBody == "" {
			gotBody = "MISSING"
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	bridge := NewHueBridge(strings.TrimPrefix(srv.URL, "https://"), "k", "b")
	if err := bridge.ActivateScene(context.Background(), "s1"); err != nil {
		t.Fatalf("ActivateScene failed: %v", err)
	}
	if gotBody != "active" {
		t.Errorf("static recall action = %q, want active", gotBody)
	}
	if err := bridge.ActivateSceneDynamic(context.Background(), "s1"); err != nil {
		t.Fatalf("ActivateSceneDynamic failed: %v", err)
	}
	if gotBody != "dynamic_palette" {
		t.Errorf("dynamic recall action = %q, want dynamic_palette", gotBody)
	}
}

func TestDemoBridge_DynamicRecall(t *testing.T) {
	d := NewDemoBridge()
	if err := d.ActivateSceneDynamic(context.Background(), "scene-energize"); err != nil {
		t.Errorf("demo dynamic recall failed: %v", err)
	}
}
