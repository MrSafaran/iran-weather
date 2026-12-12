package main

import (
	"sort"
	"strings"
	"testing"
)

func TestCityListIsSortedAndComplete(t *testing.T) {
	if len(cities) != 31 {
		t.Errorf("city count = %d, want 31", len(cities))
	}

	names := make([]string, len(cities))
	for i, city := range cities {
		names[i] = strings.ToLower(city.Name)
	}
	if !sort.StringsAreSorted(names) {
		t.Error("cities are not sorted by English name")
	}
}

func TestCityEntriesAreValidAndUnique(t *testing.T) {
	seen := make(map[string]bool, len(cities))
	for _, city := range cities {
		if city.ID == "" || city.Name == "" || city.NameFa == "" || city.Province == "" {
			t.Errorf("city %q is missing required fields: %+v", city.ID, city)
		}
		if seen[city.ID] {
			t.Errorf("duplicate city ID %q", city.ID)
		}
		seen[city.ID] = true

		// Rough bounding box for Iran; catches swapped lat/lon or typos.
		if city.Latitude < 24 || city.Latitude > 40 {
			t.Errorf("city %q latitude %v is outside Iran", city.ID, city.Latitude)
		}
		if city.Longitude < 44 || city.Longitude > 64 {
			t.Errorf("city %q longitude %v is outside Iran", city.ID, city.Longitude)
		}
	}
}

func TestFindCityNormalizesInput(t *testing.T) {
	inputs := []string{"tehran", "TEHRAN", " Tehran ", "  tehRan"}
	for _, input := range inputs {
		city, ok := findCity(input)
		if !ok {
			t.Errorf("findCity(%q) = not found, want tehran", input)
			continue
		}
		if city.ID != "tehran" {
			t.Errorf("findCity(%q) = %q, want tehran", input, city.ID)
		}
	}

	for _, input := range []string{"", "atlantis", "   "} {
		if _, ok := findCity(input); ok {
			t.Errorf("findCity(%q) = found, want not found", input)
		}
	}
}
