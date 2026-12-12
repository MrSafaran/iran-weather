export const WEATHER = {
  0: { label: "Clear sky", short: "Clear" },
  1: { label: "Mainly clear", short: "Mostly clear" },
  2: { label: "Partly cloudy", short: "Partly cloudy" },
  3: { label: "Overcast", short: "Overcast" },
  45: { label: "Fog", short: "Fog" },
  48: { label: "Freezing fog", short: "Freezing fog" },
  51: { label: "Light drizzle", short: "Drizzle" },
  53: { label: "Drizzle", short: "Drizzle" },
  55: { label: "Heavy drizzle", short: "Drizzle" },
  56: { label: "Freezing drizzle", short: "Freezing drizzle" },
  57: { label: "Heavy freezing drizzle", short: "Freezing drizzle" },
  61: { label: "Light rain", short: "Light rain" },
  63: { label: "Rain", short: "Rain" },
  65: { label: "Heavy rain", short: "Heavy rain" },
  66: { label: "Freezing rain", short: "Freezing rain" },
  67: { label: "Heavy freezing rain", short: "Freezing rain" },
  71: { label: "Light snow", short: "Light snow" },
  73: { label: "Snow", short: "Snow" },
  75: { label: "Heavy snow", short: "Heavy snow" },
  77: { label: "Snow grains", short: "Snow" },
  80: { label: "Light rain showers", short: "Showers" },
  81: { label: "Rain showers", short: "Showers" },
  82: { label: "Heavy rain showers", short: "Heavy showers" },
  85: { label: "Snow showers", short: "Snow showers" },
  86: { label: "Heavy snow showers", short: "Snow showers" },
  95: { label: "Thunderstorm", short: "Thunderstorm" },
  96: { label: "Thunderstorm with hail", short: "Storm with hail" },
  99: { label: "Severe thunderstorm with hail", short: "Severe storm" },
};

export function weatherInfo(code) {
  return WEATHER[code] || { label: "Unknown conditions", short: "Unknown" };
}

export function themeClasses(code, isDay) {
  let type = "cloudy";

  if (code === 0) type = "clear";
  else if (code === 1 || code === 2) type = "partly";
  else if (code === 45 || code === 48) type = "fog";
  else if ((code >= 51 && code <= 67) || (code >= 80 && code <= 82)) type = "rain";
  else if ((code >= 71 && code <= 77) || code === 85 || code === 86) type = "snow";
  else if (code >= 95) type = "storm";

  return `theme-${type} ${isDay ? "is-day" : "is-night"}`;
}

const WEEKDAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const WEEKDAYS_LONG = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
];
const MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];

function dateParts(value) {
  const [year, month, day] = value.split("-").map(Number);
  return new Date(year, month - 1, day);
}

export function formatHour(value) {
  if (!value || value.length < 16) return "--:--";
  return value.slice(11, 16);
}

// Open-Meteo returns local ISO timestamps, so local time is just the HH:MM part.
export const formatLocalTime = formatHour;

export function dayName(value, index) {
  if (index === 0) return "Today";
  return WEEKDAYS[dateParts(value).getDay()];
}

export function formatDateShort(value) {
  const date = dateParts(value);
  return `${MONTHS[date.getMonth()]} ${date.getDate()}`;
}

export function formatDateLong(value) {
  const date = dateParts(value);
  return `${WEEKDAYS_LONG[date.getDay()]}, ${MONTHS[date.getMonth()]} ${date.getDate()}`;
}

export function compassDirection(degrees) {
  const directions = [
    "N",
    "NNE",
    "NE",
    "ENE",
    "E",
    "ESE",
    "SE",
    "SSE",
    "S",
    "SSW",
    "SW",
    "WSW",
    "W",
    "WNW",
    "NW",
    "NNW",
  ];
  return directions[Math.round(degrees / 22.5) % 16];
}
