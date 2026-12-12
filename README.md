# Iran Weather

[![CI](../../actions/workflows/ci.yml/badge.svg)](../../actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![License](https://img.shields.io/badge/license-MIT-green)

A small full-stack weather app for 31 Iranian cities. It shows current
conditions, a 24-hour outlook, and a 7-day forecast, with all times in Iran
local time and city names in both English and Persian.

- **Frontend:** React 19 + Vite
- **Backend:** Go, standard library only (no third-party modules)
- **Weather data:** [Open-Meteo](https://open-meteo.com/) — free, no API key

## Features

- Current conditions, 24-hour hourly strip, and 7-day forecast
- 31 cities across Iran, sorted alphabetically, with Persian names
- Times pinned to `Asia/Tehran` so every city reads in local time
- Weather-aware UI theme that shifts between day/night and clear/rain/snow/storm
- City choice persisted in `localStorage`
- In-memory response cache with TTL and a hard key cap
- Single binary serves both the API and the built frontend

## Why these choices

A few decisions worth calling out, because they shape the code:

- **Standard library only on the backend.** Routing uses Go 1.22 method patterns
  (`GET /api/weather`), so there is no router dependency to justify. The whole
  API is a `net/http` mux wrapped in a small CORS middleware.
- **Upstream calls are cached, not proxied blindly.** Open-Meteo is free but
  shared; a 10-minute TTL per city keeps the app polite and fast, and the cache
  is capped so memory cannot grow without bound.
- **Static serving is SPA-aware.** Missing asset files return real `404`s while
  application routes fall back to `index.html`, and `/api` paths never fall
  through to the frontend.
- **Normalization happens server-side.** The client receives already-rounded,
  already-typed weather data, so the React layer stays presentational.

## Run locally

You need Go 1.22+ and Node.js 20.19+ (or 22.12+).

### Development (hot reload)

Terminal 1 — API on `http://localhost:8080`:

```powershell
go run .
```

Terminal 2 — React dev server on `http://localhost:5173`:

```powershell
cd web
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/api` requests to the Go server.

### Production build

```powershell
cd web
npm install
npm run build
cd ..
go run .
```

Open `http://localhost:8080`. The Go server serves the compiled React app from
`web/dist`.

To use another port, set `ADDR`, for example:

```powershell
$env:ADDR = ":3000"; go run .
```

## API

| Endpoint | Description |
| --- | --- |
| `GET /api/health` | Health check |
| `GET /api/cities` | Curated list of Iranian cities with coordinates |
| `GET /api/weather?city=tehran` | Current, hourly, and daily weather for a city |

Unknown city IDs return `400` with a JSON error. API responses send
`Cache-Control: no-store`.

## Testing

```powershell
go test ./...
```

The suite covers the parsing/normalization path against a fake Open-Meteo
server, cache behavior (hit, expiry, and upstream failure), the HTTP handlers
via `httptest`, and invariants on the city list (count, sorting, unique IDs,
plausible coordinates). CI runs `gofmt`, `go vet`, `go test -race`, and the
frontend production build on every push.

## Add or edit cities

Cities live in [`cities.go`](cities.go). Each entry needs an ASCII `ID`, English
and Persian names, province, and coordinates. The list is sorted by English name
when the server starts, and `cities_test.go` guards the count and coordinate
bounds.

## Project structure

```text
.
├── main.go              # HTTP server, routes, static frontend serving
├── main_test.go         # Handler tests via httptest
├── cities.go            # Curated Iran city list
├── cities_test.go       # City data invariants
├── weather.go           # Open-Meteo client, normalization, cache
├── weather_test.go      # Parsing, caching, and error-path tests
├── go.mod
├── LICENSE
├── .github/workflows/ci.yml
└── web
    ├── index.html
    ├── vite.config.js
    └── src
        ├── App.jsx
        ├── WeatherIcon.jsx
        ├── main.jsx
        ├── styles.css
        └── weather.js
```

Weather data is provided by Open-Meteo. This project is not affiliated with
Open-Meteo.

## License

MIT — see [LICENSE](LICENSE).
