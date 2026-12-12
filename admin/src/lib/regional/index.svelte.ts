import { fromDate, parseDateTime, toCalendarDateTime, toZoned } from "@internationalized/date";
import { app } from "$lib/stores/app.svelte";
import type { RegionalSettings } from "$lib/api/spaces";
import zones from "./timezones.json";
export const defaults: RegionalSettings = {
  timezone: "UTC",
  date_format: "MMM D, YYYY",
  time_format: "24h",
};
export function settings(): RegionalSettings {
  return { ...defaults, ...app.currentSpace?.site?.regional };
}
export const timezones = zones.filter((timeZone) => {
  try {
    new Intl.DateTimeFormat("en", { timeZone }).format();
    return true;
  } catch {
    return false;
  }
});
export function fromDateTimeInput(value: string, config = settings()): string {
  if (!value) return "";
  try {
    if (/^\d{4}-\d\d-\d\dT.*(?:Z|[+-]\d\d:\d\d)$/.test(value)) {
      const parsed = new Date(value);
      if (!Number.isFinite(parsed.getTime())) throw Error("Invalid date");
      return parsed.toISOString();
    }
    return toZoned(parseDateTime(value), config.timezone, "reject").toDate().toISOString();
  } catch {
    throw new Error(`Choose a valid, unambiguous date and time in ${config.timezone}.`);
  }
}
function asDate(value: string | Date, config = settings()): Date {
  if (value instanceof Date) return value;
  if (/^\d{4}-\d\d-\d\dT\d\d:\d\d(?::[\d.]+)?$/.test(value))
    return new Date(fromDateTimeInput(value, config));
  if (!/^\d{4}-\d\d-\d\d(?:T.*(?:Z|[+-]\d\d:\d\d))?$/.test(value))
    throw new Error("Expected an ISO date or timestamp.");
  return new Date(value);
}
export function toDateTimeInput(
  value: string | Date | null | undefined,
  config = settings(),
): string {
  if (!value) return "";
  try {
    const instant = asDate(value, config),
      wall = toCalendarDateTime(fromDate(instant, config.timezone)).toString();
    // A repeated wall time cannot identify which occurrence was stored. Keep its UTC instant.
    try {
      toZoned(parseDateTime(wall), config.timezone, "reject");
    } catch {
      return instant.toISOString();
    }
    return wall;
  } catch {
    return "";
  }
}

export function dateParts(
  value: string | Date,
  config = settings(),
): { year: number; month: number; day: number } {
  const dateOnly = typeof value === "string" && /^\d{4}-\d\d-\d\d$/.test(value);
  const date = asDate(value, config);
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: dateOnly ? "UTC" : config.timezone,
    year: "numeric",
    month: "numeric",
    day: "numeric",
  }).formatToParts(date);
  const get = (name: string) => Number(parts.find((part) => part.type === name)?.value);
  return { year: get("year"), month: get("month"), day: get("day") };
}
export function formatDate(value: string | Date | null | undefined, config = settings()): string {
  if (!value) return "—";
  try {
    const { year, month, day } = dateParts(value, config),
      mm = String(month).padStart(2, "0"),
      dd = String(day).padStart(2, "0");
    const monthDate = new Date(Date.UTC(year, month - 1, day));
    const short = new Intl.DateTimeFormat("en-US", { timeZone: "UTC", month: "short" }).format(
        monthDate,
      ),
      long = new Intl.DateTimeFormat("en-US", { timeZone: "UTC", month: "long" }).format(monthDate);
    return (
      (
        {
          "MMM D, YYYY": `${short} ${day}, ${year}`,
          "DD/MM/YYYY": `${dd}/${mm}/${year}`,
          "MM/DD/YYYY": `${mm}/${dd}/${year}`,
          "YYYY-MM-DD": `${year}-${mm}-${dd}`,
          "D MMMM YYYY": `${day} ${long} ${year}`,
        } as Record<string, string>
      )[config.date_format] ?? `${short} ${day}, ${year}`
    );
  } catch {
    return "—";
  }
}
export function formatTime(
  value: string | Date | null | undefined,
  config = settings(),
  seconds = false,
): string {
  if (!value) return "—";
  try {
    return new Intl.DateTimeFormat(config.time_format === "12h" ? "en-US" : "en-GB", {
      timeZone: config.timezone,
      hour: "2-digit",
      minute: "2-digit",
      ...(seconds ? { second: "2-digit" } : {}),
      hourCycle: config.time_format === "12h" ? "h12" : "h23",
    }).format(asDate(value, config));
  } catch {
    return "—";
  }
}
export function formatDateTime(
  value: string | Date | null | undefined,
  config = settings(),
  seconds = false,
): string {
  if (!value) return "—";
  return `${formatDate(value, config)} ${formatTime(value, config, seconds)}`;
}
export function localDateValue(value: string | Date = new Date()): string {
  const { year, month, day } = dateParts(value);
  return `${year}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
}
export function compactDate(value: string | Date): string {
  const config = settings(),
    { month, day } = dateParts(value),
    mm = String(month).padStart(2, "0"),
    dd = String(day).padStart(2, "0");
  if (config.date_format === "YYYY-MM-DD") return `${mm}-${dd}`;
  if (config.date_format === "DD/MM/YYYY") return `${dd}/${mm}`;
  if (config.date_format === "MM/DD/YYYY") return `${mm}/${dd}`;
  const short = new Intl.DateTimeFormat("en-US", {
    timeZone: config.timezone,
    month: "short",
  }).format(asDate(value));
  return config.date_format === "D MMMM YYYY" ? `${day} ${short}` : `${short} ${day}`;
}
export function displayInput(value: string, type: "date" | "datetime-local"): string {
  if (!value) return "";
  if (type === "date") return /^\d{4}-\d\d-\d\d$/.test(value) ? formatDate(value) : value;
  try {
    return formatDateTime(fromDateTimeInput(value));
  } catch {
    return value;
  }
}
export function parseInput(value: string, type: "date" | "datetime-local"): string {
  if (!value.trim()) return "";
  const cfg = settings();
  let date = value.trim(),
    clock = "";
  if (type === "datetime-local") {
    if (/^\d{4}-\d\d-\d\dT\d\d:\d\d/.test(value)) {
      fromDateTimeInput(value);
      return value;
    }
    const match = date.match(/^(.*?)\s+(\d{1,2}:\d{2}(?::\d{2})?(?:\s*[AP]M)?)$/i);
    if (!match) throw Error("Enter a date and time.");
    date = match[1];
    clock = match[2];
  }
  let year = 0,
    month = 0,
    day = 0,
    match: RegExpMatchArray | null = null;
  if ((match = date.match(/^(\d{4})-(\d{2})-(\d{2})$/))) {
    year = +match[1];
    month = +match[2];
    day = +match[3];
  } else if ((match = date.match(/^(\d{1,2})\/(\d{1,2})\/(\d{4})$/))) {
    year = +match[3];
    month = +(cfg.date_format === "MM/DD/YYYY" ? match[1] : match[2]);
    day = +(cfg.date_format === "MM/DD/YYYY" ? match[2] : match[1]);
  } else {
    const names = [
      "january",
      "february",
      "march",
      "april",
      "may",
      "june",
      "july",
      "august",
      "september",
      "october",
      "november",
      "december",
    ];
    match = date.match(/^([a-z]{3,}) (\d{1,2}),? (\d{4})$/i);
    if (match) {
      month = names.findIndex((name) => name.startsWith(match![1].toLowerCase())) + 1;
      day = +match[2];
      year = +match[3];
    } else if ((match = date.match(/^(\d{1,2}) ([a-z]{3,}) (\d{4})$/i))) {
      month = names.findIndex((name) => name.startsWith(match![2].toLowerCase())) + 1;
      day = +match[1];
      year = +match[3];
    }
  }
  const canonical = `${String(year).padStart(4, "0")}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
  // CalendarDateTime's parser validates calendar dates without involving the browser zone.
  parseDateTime(canonical + "T00:00");
  if (type === "date") return canonical;
  const time = clock.match(/^(\d{1,2}):(\d{2})(?::(\d{2}))?\s*(AM|PM)?$/i);
  if (!time) throw Error("Enter a valid time.");
  let hour = +time[1];
  if (cfg.time_format === "12h" && !time[4]) throw Error("Include AM or PM.");
  if (time[4]) {
    if (hour < 1 || hour > 12) throw Error("Enter a valid hour.");
    hour = (hour % 12) + (time[4].toUpperCase() === "PM" ? 12 : 0);
  }
  const result = `${canonical}T${String(hour).padStart(2, "0")}:${time[2]}${time[3] ? ":" + time[3] : ""}`;
  fromDateTimeInput(result);
  return result;
}

export function pickerDateTimeValue(value: string): string {
  try {
    if (/(?:Z|[+-]\d\d:\d\d)$/.test(value))
      return toCalendarDateTime(fromDate(new Date(value), settings().timezone)).toString();
    return /^\d{4}-\d\d-\d\dT\d\d:\d\d/.test(value) ? value : "";
  } catch {
    return "";
  }
}
