import { weatherInfo } from "./weather";

const CLOUD_COLOR = "#E8F2FC";
const DROP_COLOR = "#72C1FF";
const SUN_COLOR = "#FFC65C";

function iconType(code) {
  if (code === 0) return "clear";
  if (code === 1 || code === 2) return "partly";
  if (code === 45 || code === 48) return "fog";
  if (code >= 51 && code <= 57) return "drizzle";
  if ((code >= 61 && code <= 67) || (code >= 80 && code <= 82)) return "rain";
  if ((code >= 71 && code <= 77) || code === 85 || code === 86) return "snow";
  if (code >= 95) return "storm";
  return "cloudy";
}

function Sun({ cx = 32, cy = 27, r = 9 }) {
  const rays = [
    [0, -1],
    [0, 1],
    [-1, 0],
    [1, 0],
    [-0.7, -0.7],
    [0.7, 0.7],
    [-0.7, 0.7],
    [0.7, -0.7],
  ];

  return (
    <>
      <circle cx={cx} cy={cy} r={r} fill={SUN_COLOR} />
      <g stroke={SUN_COLOR} strokeWidth="2.4" strokeLinecap="round">
        {rays.map(([dx, dy], index) => (
          <line
            key={index}
            x1={cx + dx * (r + 3.5)}
            y1={cy + dy * (r + 3.5)}
            x2={cx + dx * (r + 7)}
            y2={cy + dy * (r + 7)}
          />
        ))}
      </g>
    </>
  );
}

function Moon({ x = 0, y = 0, scale = 1 }) {
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`}>
      <path
        d="M41 39.5A15.5 15.5 0 0 1 24.5 17 16 16 0 1 0 41 39.5Z"
        fill="#DCE7FF"
      />
      <circle cx="47" cy="15" r="1.4" fill="#DCE7FF" opacity="0.75" />
      <circle cx="52" cy="23" r="1" fill="#DCE7FF" opacity="0.6" />
    </g>
  );
}

function Cloud({ x = 0, y = 0, scale = 1, fill = CLOUD_COLOR, opacity = 1 }) {
  return (
    <g transform={`translate(${x} ${y}) scale(${scale})`} fill={fill} opacity={opacity}>
      <circle cx="23" cy="35" r="9" />
      <circle cx="33" cy="28" r="12" />
      <circle cx="43" cy="35" r="8" />
      <rect x="18" y="34" width="30" height="11" rx="5.5" />
    </g>
  );
}

function Snowflake({ x, y }) {
  return (
    <g stroke="#CFE9FF" strokeWidth="1.8" strokeLinecap="round">
      <path d={`M${x} ${y - 4}v8`} />
      <path d={`M${x - 3.5} ${y - 2}l7 4`} />
      <path d={`M${x - 3.5} ${y + 2}l7 -4`} />
    </g>
  );
}

export default function WeatherIcon({
  code,
  isDay = true,
  size = 48,
  className = "",
  decorative = false,
}) {
  const type = iconType(code);
  const label = weatherInfo(code).label;
  let content;

  switch (type) {
    case "clear":
      content = isDay ? <Sun cx={32} cy={30} r={11} /> : <Moon />;
      break;

    case "partly":
      content = (
        <>
          {isDay ? (
            <Sun cx={24} cy={21} r={8} />
          ) : (
            <Moon x={-7} y={-7} scale={0.78} />
          )}
          <Cloud x={4} y={6} />
        </>
      );
      break;

    case "fog":
      content = (
        <>
          <Cloud y={-7} opacity={0.92} />
          <g stroke="#D7E7F7" strokeWidth="2.8" strokeLinecap="round" opacity="0.9">
            <path d="M15 49h34" />
            <path d="M20 57h24" />
          </g>
        </>
      );
      break;

    case "drizzle":
      content = (
        <>
          <Cloud y={-4} />
          <g stroke={DROP_COLOR} strokeWidth="2.5" strokeLinecap="round">
            <path d="M24 48l-1.5 4" />
            <path d="M33 48l-1.5 4" />
            <path d="M42 48l-1.5 4" />
          </g>
        </>
      );
      break;

    case "rain":
      content = (
        <>
          <Cloud y={-4} />
          <g stroke={DROP_COLOR} strokeWidth="2.7" strokeLinecap="round">
            <path d="M23 48l-3 7" />
            <path d="M32 48l-3 7" />
            <path d="M41 48l-3 7" />
          </g>
        </>
      );
      break;

    case "snow":
      content = (
        <>
          <Cloud y={-5} />
          <Snowflake x={24} y={52} />
          <Snowflake x={33} y={57} />
          <Snowflake x={42} y={52} />
        </>
      );
      break;

    case "storm":
      content = (
        <>
          <Cloud y={-8} />
          <path
            d="M34 35 25 49h7l-3 11 12-15h-7l4-10z"
            fill="#FFD166"
            stroke="#FFD166"
            strokeLinejoin="round"
          />
        </>
      );
      break;

    default:
      content = (
        <>
          <Cloud x={-5} y={-6} scale={0.92} fill="#AFC9E1" opacity={0.5} />
          <Cloud x={4} y={4} />
        </>
      );
  }

  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 64 64"
      fill="none"
      className={`weather-icon ${className}`.trim()}
      role={decorative ? undefined : "img"}
      aria-label={decorative ? undefined : label}
      aria-hidden={decorative ? "true" : undefined}
      focusable="false"
    >
      {content}
    </svg>
  );
}
