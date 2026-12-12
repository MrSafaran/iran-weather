import { useEffect, useState } from "react";
import WeatherIcon from "./WeatherIcon";
import {
  compassDirection,
  dayName,
  formatDateLong,
  formatDateShort,
  formatHour,
  formatLocalTime,
  themeClasses,
  weatherInfo,
} from "./weather";

const DEFAULT_CITY = "tehran";

function storedCity() {
  try {
    return window.localStorage.getItem("iran-weather-city") || DEFAULT_CITY;
  } catch {
    return DEFAULT_CITY;
  }
}

async function fetchJSON(url, signal) {
  const response = await fetch(url, { signal });
  let data = null;
  try {
    data = await response.json();
  } catch {
    // The status code still gives us a useful error below.
  }
  if (!response.ok) {
    throw new Error(data?.error || `Request failed (${response.status})`);
  }
  return data;
}

export default function App() {
  const [cities, setCities] = useState([]);
  const [cityId, setCityId] = useState(storedCity);
  const [weather, setWeather] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [citiesError, setCitiesError] = useState("");
  const [refreshToken, setRefreshToken] = useState(0);

  useEffect(() => {
    const controller = new AbortController();

    fetchJSON("/api/cities", controller.signal)
      .then((data) => {
        setCities(data);
        setCitiesError("");
      })
      .catch((err) => {
        if (err.name !== "AbortError") {
          setCitiesError("The city list could not be loaded. Try refreshing the page.");
        }
      });

    return () => controller.abort();
  }, []);

  useEffect(() => {
    try {
      window.localStorage.setItem("iran-weather-city", cityId);
    } catch {
      // Private browsing can block localStorage; the app still works.
    }
  }, [cityId]);

  useEffect(() => {
    if (cities.length > 0 && !cities.some((city) => city.id === cityId)) {
      setCityId(DEFAULT_CITY);
    }
  }, [cities, cityId]);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError("");
    setWeather((current) => (current && current.city.id !== cityId ? null : current));

    fetchJSON(`/api/weather?city=${encodeURIComponent(cityId)}`, controller.signal)
      .then((data) => {
        setWeather(data);
        setLoading(false);
      })
      .catch((err) => {
        if (err.name === "AbortError") return;
        setError(err.message || "Could not load the weather.");
        setLoading(false);
      });

    return () => controller.abort();
  }, [cityId, refreshToken]);

  const selectedCity = cities.find((city) => city.id === cityId);
  const theme = weather
    ? themeClasses(weather.current.weatherCode, weather.current.isDay)
    : "theme-clear is-night";

  function refresh() {
    setRefreshToken((value) => value + 1);
  }

  return (
    <div className={`app ${theme}`}>
      <div className="ambient" aria-hidden="true">
        <span className="orb orb-a" />
        <span className="orb orb-b" />
      </div>

      <div className="shell">
        <header className="topbar">
          <div className="brand">
            <span className="brand-icon">
              <WeatherIcon
                code={weather ? weather.current.weatherCode : 2}
                isDay={weather ? weather.current.isDay : true}
                size={28}
                decorative
              />
            </span>
            <span className="brand-copy">
              <strong>Iran Weather</strong>
              <span lang="fa" dir="rtl">
                هوای ایران
              </span>
            </span>
          </div>

          <div className="controls">
            <div className="city-control">
              <label htmlFor="city-select">City</label>
              <div className="select-shell">
                <select
                  id="city-select"
                  value={cityId}
                  onChange={(event) => setCityId(event.target.value)}
                  disabled={cities.length === 0}
                >
                  {cities.length === 0 ? (
                    <option value={cityId}>Loading cities…</option>
                  ) : (
                    cities.map((city) => (
                      <option key={city.id} value={city.id}>
                        {city.name} · {city.nameFa}
                      </option>
                    ))
                  )}
                </select>
                <ChevronIcon />
              </div>
            </div>

            <button
              type="button"
              className={`refresh-button ${loading ? "is-spinning" : ""}`}
              onClick={refresh}
              disabled={loading}
              title="Refresh weather"
            >
              <RefreshIcon />
              <span className="sr-only">Refresh weather</span>
            </button>
          </div>
        </header>

        {citiesError && (
          <div className="notice" role="status">
            {citiesError}
          </div>
        )}

        <main>
          {weather ? (
            <>
              {error && (
                <div className="error-banner" role="alert">
                  <span>{error}</span>
                  <button type="button" onClick={refresh}>
                    Try again
                  </button>
                </div>
              )}
              <Dashboard key={weather.updatedAt} weather={weather} />
            </>
          ) : loading ? (
            <LoadingPanel cityName={selectedCity?.name} />
          ) : (
            <ErrorPanel message={error} onRetry={refresh} />
          )}
        </main>

        <footer className="footer">
          <span>
            Forecast data by{" "}
            <a href="https://open-meteo.com/" target="_blank" rel="noreferrer">
              Open-Meteo
            </a>{" "}
            · free, no API key
          </span>
          <span>
            Local time in Iran{cities.length > 0 ? ` · ${cities.length} cities` : ""}
          </span>
        </footer>
      </div>
    </div>
  );
}

function Dashboard({ weather }) {
  return (
    <div className="dashboard">
      <CurrentCard weather={weather} />
      <HourlyCard weather={weather} />
      <ForecastCard weather={weather} />
    </div>
  );
}

function CurrentCard({ weather }) {
  const { city, current, daily } = weather;
  const today = daily[0] || {};
  const info = weatherInfo(current.weatherCode);

  return (
    <section className="panel current-card">
      <div className="current-head">
        <div>
          <p className="eyebrow">Current conditions</p>
          <div className="city-title">
            <h1>{city.name}</h1>
            <span className="city-fa" lang="fa" dir="rtl">
              {city.nameFa}
            </span>
          </div>
          <p className="city-meta">
            {city.province} · {formatLocalTime(current.time)} local time
          </p>
        </div>
        <span className="live-pill">
          <span className="live-dot" />
          Live
        </span>
      </div>

      <div className="current-body">
        <div className="current-copy">
          <div className="temperature">
            <span className="temp-value">{Math.round(current.temperature)}</span>
            <span className="temp-unit">°C</span>
          </div>
          <div className="condition-line">
            <WeatherIcon
              code={current.weatherCode}
              isDay={current.isDay}
              size={26}
              decorative
            />
            <span>{info.label}</span>
          </div>
          <p className="feels-line">
            Feels like {Math.round(current.apparentTemperature)}°
            <span className="dot">·</span>
            H {formatTemp(today.temperatureMax)} L {formatTemp(today.temperatureMin)}
          </p>
        </div>

        <div className="hero-art">
          <WeatherIcon
            code={current.weatherCode}
            isDay={current.isDay}
            size={178}
            decorative
          />
        </div>
      </div>

      <div className="metrics">
        <Metric
          type="humidity"
          label="Humidity"
          value={`${current.humidity}%`}
          hint="Relative"
        />
        <Metric
          type="wind"
          label="Wind"
          value={`${Math.round(current.windSpeed)} km/h`}
          hint={`${compassDirection(current.windDirection)} · ${current.windDirection}°`}
        />
        <Metric
          type="rain"
          label="Rain chance"
          value={`${today.precipitationProbabilityMax ?? 0}%`}
          hint="Today"
        />
        <Metric
          type="temp"
          label="Feels like"
          value={`${Math.round(current.apparentTemperature)}°`}
          hint="Apparent"
        />
      </div>
    </section>
  );
}

function ForecastCard({ weather }) {
  const { daily } = weather;
  const today = daily[0];
  const weekMin = daily.length
    ? Math.min(...daily.map((day) => day.temperatureMin))
    : 0;
  const weekMax = daily.length
    ? Math.max(...daily.map((day) => day.temperatureMax))
    : 1;
  const span = Math.max(1, weekMax - weekMin);

  return (
    <section className="panel forecast-card">
      <div className="panel-head">
        <div>
          <p className="eyebrow">Outlook</p>
          <h2>7-day forecast</h2>
        </div>
        <span className="panel-note">
          {today ? formatDateLong(today.date) : ""}
        </span>
      </div>

      <div className="forecast-list">
        {daily.map((day, index) => {
          const info = weatherInfo(day.weatherCode);
          const left = ((day.temperatureMin - weekMin) / span) * 100;
          const width = Math.max(
            10,
            ((day.temperatureMax - day.temperatureMin) / span) * 100,
          );

          return (
            <div
              className={`forecast-row ${index === 0 ? "is-today" : ""}`}
              key={day.date}
            >
              <span className="forecast-day">
                <strong>{dayName(day.date, index)}</strong>
                <span>{formatDateShort(day.date)}</span>
              </span>
              <WeatherIcon
                code={day.weatherCode}
                isDay
                size={30}
                decorative
              />
              <span className="forecast-condition">{info.short}</span>
              <span
                className={`forecast-rain ${
                  day.precipitationProbabilityMax >= 20 ? "is-likely" : ""
                }`}
              >
                {day.precipitationProbabilityMax > 0
                  ? `${day.precipitationProbabilityMax}%`
                  : ""}
              </span>
              <span className="forecast-temps">
                <span>{Math.round(day.temperatureMin)}°</span>
                <span className="temp-track" aria-hidden="true">
                  <span
                    style={{
                      left: `${left}%`,
                      width: `${width}%`,
                    }}
                  />
                </span>
                <span>{Math.round(day.temperatureMax)}°</span>
              </span>
            </div>
          );
        })}
      </div>

      <div className="sun-strip">
        <div className="sun-item">
          <SunriseIcon />
          <span>
            <span>Sunrise</span>
            <strong>{formatLocalTime(today?.sunrise)}</strong>
          </span>
        </div>
        <div className="sun-item">
          <SunsetIcon />
          <span>
            <span>Sunset</span>
            <strong>{formatLocalTime(today?.sunset)}</strong>
          </span>
        </div>
      </div>
    </section>
  );
}

function HourlyCard({ weather }) {
  return (
    <section className="panel hourly-card">
      <div className="panel-head">
        <div>
          <p className="eyebrow">Next 24 hours</p>
          <h2>Hourly forecast</h2>
        </div>
        <span className="panel-note">Local time · rain chance</span>
      </div>

      <div
        className="hourly-scroll"
        tabIndex={0}
        aria-label="Hourly forecast, scroll horizontally"
      >
        {weather.hourly.map((hour, index) => (
          <div className={`hour ${index === 0 ? "is-now" : ""}`} key={hour.time}>
            <span className="hour-time">
              {index === 0 ? "Now" : formatHour(hour.time)}
            </span>
            <WeatherIcon
              code={hour.weatherCode}
              isDay={hour.isDay}
              size={30}
              decorative
            />
            <strong className="hour-temp">{Math.round(hour.temperature)}°</strong>
            <span
              className={`hour-rain ${
                hour.precipitationProbability >= 20 ? "is-likely" : ""
              }`}
            >
              {hour.precipitationProbability > 0
                ? `${hour.precipitationProbability}%`
                : "—"}
            </span>
          </div>
        ))}
      </div>
    </section>
  );
}

function Metric({ type, label, value, hint }) {
  return (
    <div className="metric">
      <span className="metric-icon">
        <MetricIcon type={type} />
      </span>
      <span className="metric-copy">
        <span className="metric-label">{label}</span>
        <strong>{value}</strong>
        <span className="metric-hint">{hint}</span>
      </span>
    </div>
  );
}

function LoadingPanel({ cityName }) {
  return (
    <section className="panel state-panel">
      <span className="loader-ring" aria-hidden="true" />
      <p className="eyebrow">Reading the sky</p>
      <h2>Checking {cityName || "your city"}…</h2>
      <p>Fresh conditions and a 7-day outlook from Open-Meteo.</p>
    </section>
  );
}

function ErrorPanel({ message, onRetry }) {
  return (
    <section className="panel state-panel">
      <span className="state-icon" aria-hidden="true">
        ⚠
      </span>
      <p className="eyebrow">Something went wrong</p>
      <h2>Weather unavailable</h2>
      <p>{message || "The weather service could not be reached."}</p>
      <button type="button" className="primary-button" onClick={onRetry}>
        Try again
      </button>
    </section>
  );
}

function formatTemp(value) {
  return Number.isFinite(value) ? `${Math.round(value)}°` : "—";
}

function MetricIcon({ type }) {
  const props = {
    width: 18,
    height: 18,
    viewBox: "0 0 24 24",
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.8,
    strokeLinecap: "round",
    strokeLinejoin: "round",
  };

  if (type === "humidity") {
    return (
      <svg {...props}>
        <path d="M12 3.5S6.5 9.7 6.5 14a5.5 5.5 0 0 0 11 0C17.5 9.7 12 3.5 12 3.5Z" />
        <path d="M9.5 15.2a2.6 2.6 0 0 0 2.5 2.3" />
      </svg>
    );
  }
  if (type === "wind") {
    return (
      <svg {...props}>
        <path d="M3 8h11a2.5 2.5 0 1 0-2.4-3.2" />
        <path d="M3 12h15a2.5 2.5 0 1 1-2.4 3.2" />
        <path d="M3 16h7" />
      </svg>
    );
  }
  if (type === "rain") {
    return (
      <svg {...props}>
        <path d="M7 15.5a4 4 0 0 1 .2-8 5.5 5.5 0 0 1 10.5 1.1A3.4 3.4 0 0 1 17.5 15.5" />
        <path d="M8.5 18.5l-1 2" />
        <path d="M12.5 18.5l-1 2" />
        <path d="M16.5 18.5l-1 2" />
      </svg>
    );
  }
  return (
    <svg {...props}>
      <path d="M10 13.5V5a2 2 0 1 1 4 0v8.5a4.5 4.5 0 1 1-4 0Z" />
      <path d="M12 8v7" />
    </svg>
  );
}

function RefreshIcon() {
  return (
    <svg
      width="18"
      height="18"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.9"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M20 11a8 8 0 1 0-2.3 6.3" />
      <path d="M20 5v6h-6" />
    </svg>
  );
}

function ChevronIcon() {
  return (
    <svg
      className="chevron"
      width="16"
      height="16"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="m7 10 5 5 5-5" />
    </svg>
  );
}

function SunriseIcon() {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M3 18h18" />
      <path d="M7 18a5 5 0 0 1 10 0" />
      <path d="M12 3v4" />
      <path d="m5.6 8.6 2.1 2.1" />
      <path d="m18.4 8.6-2.1 2.1" />
    </svg>
  );
}

function SunsetIcon() {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.7"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M3 18h18" />
      <path d="M7 18a5 5 0 0 1 10 0" />
      <path d="M12 7V3" />
      <path d="m9 6 3 3 3-3" />
      <path d="M3 22h18" />
    </svg>
  );
}
