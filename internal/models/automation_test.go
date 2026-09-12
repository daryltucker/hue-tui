package models

import (
	"testing"
)

func TestAutomationsByRoom(t *testing.T) {
	automations := []*Automation{
		{ID: "a1", Name: "Weekday", RoomID: "room-bedroom"},
		{ID: "a2", Name: "Go to sleep", RoomID: "room-bedroom"},
		{ID: "a3", Name: "Day", RoomID: "room-office"},
		{ID: "a4", Name: "Tap switch", RoomID: ""},
	}

	grouped := AutomationsByRoom(automations)

	if len(grouped["room-bedroom"]) != 2 {
		t.Errorf("Expected 2 bedroom automations, got %d", len(grouped["room-bedroom"]))
	}
	if len(grouped["room-office"]) != 1 {
		t.Errorf("Expected 1 office automation, got %d", len(grouped["room-office"]))
	}
	if len(grouped[""]) != 1 {
		t.Errorf("Expected 1 unbound automation, got %d", len(grouped[""]))
	}
	if grouped["room-bedroom"][0].Name != "Weekday" {
		t.Errorf("Expected order preserved, got %s", grouped["room-bedroom"][0].Name)
	}
}

func TestAutomationsByRoom_Empty(t *testing.T) {
	grouped := AutomationsByRoom(nil)
	if len(grouped) != 0 {
		t.Errorf("Expected empty map, got %d groups", len(grouped))
	}
}
