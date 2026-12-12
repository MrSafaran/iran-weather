package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// weatherFixture is a trimmed Open-Meteo response: the current hour is 10:00
// and the hourly array also contains earlier slots that must be skipped.
const weatherFixture = `{
  "timezone": "Asia/Tehran",
  "current": {
    "time": "2026-12-12T10:00",
    "temperature_2m": 12.34,
    "relative_humidity_2m": 55.6,
    "apparent_temperature": 11.04,
    "is_day": 1,
    "precipitation": 0.4,
    "weather_code": 3,
    "wind_speed_10m": 14.2,
    "wind_direction_10m": 270.4
  },
  "hourly": {
    "time": ["2026-12-12T08:00", "2026-12-12T09:00", "2026-12-12T10:00", "2026-12-12T11:00"],
    "temperature_2m": [8.1, 9.2, 10.3, 11.4],
    "weather_code": [0, 1, 2, 3],
    "precipitation_probability": [0, 5, 10, 15],
    "is_day": [1, 1, 1, 1]
  },
  "daily": {
    "time": ["2026-12-12"],
    "weather_code": [3],
    "temperature_2m_max": [15.5],
    "temperature_2m_min": [6.4],
    "sunrise": ["2026-12-12T07:01"],
    "sunset": ["2026-12-12T16:58"],
    "precipitation_probability_max": [20]
  }
}`

// staleFixture has only hours that predate the current time, so no forecast
// slot should be returned.
const staleFixture = `{
  "timezone": "Asia/Tehran",
  "current": {"time": "2026-12-12T10:00", "temperature_2m": 12, "is_day": 1},
  "hourly": {
    "time": ["2026-12-12T06:00", "2026-12-12T07:00", "2026-12-12T08:00", "2026-12-12T09:00"],
    "temperature_2m": [1, 2, 3, 4],
    "weather_code": [0, 0, 0, 0],
    "precipitation_probability": [0, 0, 0, 0],
    "is_day": [1, 1, 1, 1]
  },
  "daily": {
    "time": [],
    "weather_code": [],
    "temperature_2m_max": [],
    "temperature_2m_min": [],
    "sunrise": [],
    "sunset": [],
    "precipitation_probability_max": []
  }
}`

func newFixtureServer(t *testing.T, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

func TestHourKey(t *testing.T) {
	tests := map[string]string{
		"2026-12-12T10:00": "2026-12-12T10:00",
		"2026-12-12T10:59": "2026-12-12T10:00",
		"2026-12-12T23":    "2026-12-12T23:00",
		"":                 "",
	}
	for input, want := range tests {
		if got := hourKey(input); got != want {
			t.Errorf("hourKey(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRound1(t *testing.T) {
	tests := map[float64]float64{
		12.34: 12.3,
		12.35: 12.4,
		2.0:   2.0,
		-1.25: -1.3,
		0:     0,
	}
	for input, want := range tests {
		if got := round1(input); got != want {
			t.Errorf("round1(%v) = %v, want %v", input, got, want)
		}
	}
}

func TestSliceHelpersReturnZeroOutsideBounds(t *testing.T) {
	floats := []float64{1.6, 2.4}
	if got := floatAt(floats, 0); got != 2 {
		t.Errorf("floatAt in range = %d, want 2", got)
	}
	if got := floatAt(floats, -1); got != 0 {
		t.Errorf("floatAt below range = %d, want 0", got)
	}
	if got := floatAt(floats, 99); got != 0 {
		t.Errorf("floatAt above range = %d, want 0", got)
	}

	ints := []int{7}
	if got := intAt(ints, 0); got != 7 {
		t.Errorf("intAt in range = %d, want 7", got)
	}
	if got := intAt(ints, 1); got != 0 {
		t.Errorf("intAt out of range = %d, want 0", got)
	}

	strs := []string{"x"}
	if got := stringValue(strs, 0); got != "x" {
		t.Errorf("stringValue in range = %q, want x", got)
	}
	if got := stringValue(strs, 5); got != "" {
		t.Errorf("stringValue out of range = %q, want empty", got)
	}
}

func TestWeatherServiceParsesResponse(t *testing.T) {
	server := newFixtureServer(t, weatherFixture)
	svc := NewWeatherService()
	svc.baseURL = server.URL

	city, ok := findCity("tehran")
	if !ok {
		t.Fatal("tehran not found in city list")
	}

	result, err := svc.Get(context.Background(), city)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}

	if result.City.ID != "tehran" {
		t.Errorf("city id = %q, want tehran", result.City.ID)
	}
	if result.Timezone != "Asia/Tehran" {
		t.Errorf("timezone = %q, want Asia/Tehran", result.Timezone)
	}
	if result.Current.Temperature != 12.3 {
		t.Errorf("temperature = %v, want 12.3", result.Current.Temperature)
	}
	if result.Current.ApparentTemperature != 11.0 {
		t.Errorf("apparent = %v, want 11.0", result.Current.ApparentTemperature)
	}
	if result.Current.Humidity != 56 {
		t.Errorf("humidity = %d, want 56", result.Current.Humidity)
	}
	if result.Current.WindDirection != 270 {
		t.Errorf("wind direction = %d, want 270", result.Current.WindDirection)
	}
	if !result.Current.IsDay {
		t.Error("isDay = false, want true")
	}

	// Slots before the current hour must be dropped: 08:00 and 09:00 are gone.
	if len(result.Hourly) != 2 {
		t.Fatalf("hourly length = %d, want 2", len(result.Hourly))
	}
	if result.Hourly[0].Time != "2026-12-12T10:00" {
		t.Errorf("first hour = %q, want 2026-12-12T10:00", result.Hourly[0].Time)
	}
	if result.Hourly[0].PrecipitationProbability != 10 {
		t.Errorf("first hour rain = %d, want 10", result.Hourly[0].PrecipitationProbability)
	}

	if len(result.Daily) != 1 {
		t.Fatalf("daily length = %d, want 1", len(result.Daily))
	}
	if result.Daily[0].TemperatureMax != 15.5 || result.Daily[0].TemperatureMin != 6.4 {
		t.Errorf("daily temps = %v/%v, want 15.5/6.4",
			result.Daily[0].TemperatureMax, result.Daily[0].TemperatureMin)
	}
	if result.Daily[0].Sunrise != "2026-12-12T07:01" {
		t.Errorf("sunrise = %q", result.Daily[0].Sunrise)
	}
}

func TestWeatherServiceDropsStaleHours(t *testing.T) {
	server := newFixtureServer(t, staleFixture)
	svc := NewWeatherService()
	svc.baseURL = server.URL

	city, _ := findCity("tehran")
	result, err := svc.Get(context.Background(), city)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if len(result.Hourly) != 0 {
		t.Errorf("hourly length = %d, want 0 (all slots are in the past)", len(result.Hourly))
	}
}

func TestWeatherServiceCachesResponses(t *testing.T) {
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(weatherFixture))
	}))
	defer server.Close()

	svc := NewWeatherService()
	svc.baseURL = server.URL

	city, _ := findCity("tehran")
	for i := 0; i < 3; i++ {
		if _, err := svc.Get(context.Background(), city); err != nil {
			t.Fatalf("Get call %d failed: %v", i, err)
		}
	}

	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("upstream requests = %d, want 1 (cache should serve the rest)", got)
	}
}

func TestWeatherServiceReplacesExpiredEntry(t *testing.T) {
	server := newFixtureServer(t, weatherFixture)
	svc := NewWeatherService()
	svc.baseURL = server.URL

	city, _ := findCity("tehran")
	svc.cache[city.ID] = cachedWeather{
		at:   time.Now().Add(-2 * cacheTTL),
		data: WeatherResult{Timezone: "stale"},
	}

	result, err := svc.Get(context.Background(), city)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if result.Timezone == "stale" {
		t.Error("expired cache entry was served instead of refreshing")
	}
}

func TestWeatherServicePropagatesUpstreamError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream down", http.StatusInternalServerError)
	}))
	defer server.Close()

	svc := NewWeatherService()
	svc.baseURL = server.URL

	city, _ := findCity("tehran")
	if _, err := svc.Get(context.Background(), city); err == nil {
		t.Fatal("expected an error for a 500 response, got nil")
	}
}
