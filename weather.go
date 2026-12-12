package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	openMeteoURL = "https://api.open-meteo.com/v1/forecast"
	cacheTTL     = 10 * time.Minute
	// maxCacheKeys bounds memory use even if many cities are requested.
	maxCacheKeys = 64
)

type WeatherService struct {
	client  *http.Client
	baseURL string
	mu      sync.Mutex
	cache   map[string]cachedWeather
}

type cachedWeather struct {
	at   time.Time
	data WeatherResult
}

type WeatherResult struct {
	City      City            `json:"city"`
	Current   CurrentWeather  `json:"current"`
	Hourly    []HourlyWeather `json:"hourly"`
	Daily     []DailyWeather  `json:"daily"`
	Timezone  string          `json:"timezone"`
	UpdatedAt string          `json:"updatedAt"`
}

type CurrentWeather struct {
	Time                string  `json:"time"`
	Temperature         float64 `json:"temperature"`
	ApparentTemperature float64 `json:"apparentTemperature"`
	Humidity            int     `json:"humidity"`
	Precipitation       float64 `json:"precipitation"`
	WeatherCode         int     `json:"weatherCode"`
	WindSpeed           float64 `json:"windSpeed"`
	WindDirection       int     `json:"windDirection"`
	IsDay               bool    `json:"isDay"`
}

type HourlyWeather struct {
	Time                     string  `json:"time"`
	Temperature              float64 `json:"temperature"`
	WeatherCode              int     `json:"weatherCode"`
	PrecipitationProbability int     `json:"precipitationProbability"`
	IsDay                    bool    `json:"isDay"`
}

type DailyWeather struct {
	Date                        string  `json:"date"`
	WeatherCode                 int     `json:"weatherCode"`
	TemperatureMax              float64 `json:"temperatureMax"`
	TemperatureMin              float64 `json:"temperatureMin"`
	PrecipitationProbabilityMax int     `json:"precipitationProbabilityMax"`
	Sunrise                     string  `json:"sunrise"`
	Sunset                      string  `json:"sunset"`
}

type openMeteoResponse struct {
	Timezone string `json:"timezone"`
	Current  struct {
		Time                string  `json:"time"`
		Temperature2m       float64 `json:"temperature_2m"`
		RelativeHumidity2m  float64 `json:"relative_humidity_2m"`
		ApparentTemperature float64 `json:"apparent_temperature"`
		IsDay               int     `json:"is_day"`
		Precipitation       float64 `json:"precipitation"`
		WeatherCode         int     `json:"weather_code"`
		WindSpeed10m        float64 `json:"wind_speed_10m"`
		WindDirection10m    float64 `json:"wind_direction_10m"`
	} `json:"current"`
	Hourly struct {
		Time                     []string  `json:"time"`
		Temperature2m            []float64 `json:"temperature_2m"`
		WeatherCode              []int     `json:"weather_code"`
		PrecipitationProbability []float64 `json:"precipitation_probability"`
		IsDay                    []int     `json:"is_day"`
	} `json:"hourly"`
	Daily struct {
		Time                        []string  `json:"time"`
		WeatherCode                 []int     `json:"weather_code"`
		Temperature2mMax            []float64 `json:"temperature_2m_max"`
		Temperature2mMin            []float64 `json:"temperature_2m_min"`
		Sunrise                     []string  `json:"sunrise"`
		Sunset                      []string  `json:"sunset"`
		PrecipitationProbabilityMax []float64 `json:"precipitation_probability_max"`
	} `json:"daily"`
}

func NewWeatherService() *WeatherService {
	return &WeatherService{
		client:  &http.Client{Timeout: 12 * time.Second},
		baseURL: openMeteoURL,
		cache:   make(map[string]cachedWeather),
	}
}

// Get returns cached weather when possible, otherwise asks Open-Meteo.
func (s *WeatherService) Get(ctx context.Context, city City) (WeatherResult, error) {
	s.mu.Lock()
	if entry, ok := s.cache[city.ID]; ok {
		if time.Since(entry.at) < cacheTTL {
			s.mu.Unlock()
			return entry.data, nil
		}
		delete(s.cache, city.ID)
	}
	s.mu.Unlock()

	result, err := s.fetch(ctx, city)
	if err != nil {
		return WeatherResult{}, err
	}

	s.mu.Lock()
	// Drop expired entries before growing, and refuse to exceed the cap so a
	// burst of distinct cities cannot grow the map without bound.
	if len(s.cache) >= maxCacheKeys {
		now := time.Now()
		for id, entry := range s.cache {
			if now.Sub(entry.at) >= cacheTTL {
				delete(s.cache, id)
			}
		}
	}
	if len(s.cache) < maxCacheKeys {
		s.cache[city.ID] = cachedWeather{at: time.Now(), data: result}
	}
	s.mu.Unlock()

	return result, nil
}

func (s *WeatherService) fetch(ctx context.Context, city City) (WeatherResult, error) {
	query := url.Values{}
	query.Set("latitude", strconv.FormatFloat(city.Latitude, 'f', 4, 64))
	query.Set("longitude", strconv.FormatFloat(city.Longitude, 'f', 4, 64))
	query.Set("current", "temperature_2m,relative_humidity_2m,apparent_temperature,is_day,precipitation,weather_code,wind_speed_10m,wind_direction_10m")
	query.Set("hourly", "temperature_2m,weather_code,precipitation_probability,is_day")
	query.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min,sunrise,sunset,precipitation_probability_max")
	query.Set("timezone", "Asia/Tehran")
	query.Set("forecast_days", "7")
	query.Set("temperature_unit", "celsius")
	query.Set("wind_speed_unit", "kmh")
	query.Set("precipitation_unit", "mm")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseURL+"?"+query.Encode(), nil)
	if err != nil {
		return WeatherResult{}, fmt.Errorf("create weather request: %w", err)
	}
	req.Header.Set("User-Agent", "IranWeather/1.0")

	resp, err := s.client.Do(req)
	if err != nil {
		return WeatherResult{}, fmt.Errorf("fetch weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = resp.Status
		}
		return WeatherResult{}, fmt.Errorf("open-meteo returned %s: %s", resp.Status, message)
	}

	var raw openMeteoResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return WeatherResult{}, fmt.Errorf("decode weather response: %w", err)
	}

	current := CurrentWeather{
		Time:                raw.Current.Time,
		Temperature:         round1(raw.Current.Temperature2m),
		ApparentTemperature: round1(raw.Current.ApparentTemperature),
		Humidity:            int(math.Round(raw.Current.RelativeHumidity2m)),
		Precipitation:       round1(raw.Current.Precipitation),
		WeatherCode:         raw.Current.WeatherCode,
		WindSpeed:           round1(raw.Current.WindSpeed10m),
		WindDirection:       int(math.Round(raw.Current.WindDirection10m)) % 360,
		IsDay:               raw.Current.IsDay == 1,
	}

	// Return the next 24 hourly slots, starting at the current hour. If no slot
	// matches (e.g. every timestamp is stale), start past the end so we return
	// nothing rather than replaying earlier hours.
	hourly := make([]HourlyWeather, 0, 24)
	start := hourKey(current.Time)
	startIndex := len(raw.Hourly.Time)
	for i, t := range raw.Hourly.Time {
		if hourKey(t) >= start {
			startIndex = i
			break
		}
	}
	for i := startIndex; i < len(raw.Hourly.Time) && len(hourly) < 24; i++ {
		if i >= len(raw.Hourly.Temperature2m) || i >= len(raw.Hourly.WeatherCode) {
			break
		}
		hourly = append(hourly, HourlyWeather{
			Time:                     raw.Hourly.Time[i],
			Temperature:              round1(raw.Hourly.Temperature2m[i]),
			WeatherCode:              raw.Hourly.WeatherCode[i],
			PrecipitationProbability: floatAt(raw.Hourly.PrecipitationProbability, i),
			IsDay:                    intAt(raw.Hourly.IsDay, i) == 1,
		})
	}

	daily := make([]DailyWeather, 0, len(raw.Daily.Time))
	for i, date := range raw.Daily.Time {
		if i >= len(raw.Daily.WeatherCode) || i >= len(raw.Daily.Temperature2mMax) || i >= len(raw.Daily.Temperature2mMin) {
			break
		}
		daily = append(daily, DailyWeather{
			Date:                        date,
			WeatherCode:                 raw.Daily.WeatherCode[i],
			TemperatureMax:              round1(raw.Daily.Temperature2mMax[i]),
			TemperatureMin:              round1(raw.Daily.Temperature2mMin[i]),
			PrecipitationProbabilityMax: floatAt(raw.Daily.PrecipitationProbabilityMax, i),
			Sunrise:                     stringValue(raw.Daily.Sunrise, i),
			Sunset:                      stringValue(raw.Daily.Sunset, i),
		})
	}

	return WeatherResult{
		City:      city,
		Current:   current,
		Hourly:    hourly,
		Daily:     daily,
		Timezone:  raw.Timezone,
		UpdatedAt: time.Now().Format(time.RFC3339),
	}, nil
}

func hourKey(value string) string {
	if len(value) >= 13 {
		return value[:13] + ":00"
	}
	return value
}

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}

func floatAt(values []float64, index int) int {
	if index < 0 || index >= len(values) {
		return 0
	}
	return int(math.Round(values[index]))
}

func intAt(values []int, index int) int {
	if index < 0 || index >= len(values) {
		return 0
	}
	return values[index]
}

func stringValue(values []string, index int) string {
	if index < 0 || index >= len(values) {
		return ""
	}
	return values[index]
}
