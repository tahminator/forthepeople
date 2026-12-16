export function formatDate(date: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" });

  return formatter.format(new Date(`${date}T00:00:00`));
}

export function formatShortDate(date: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, { month: "short", day: "numeric" });

  return formatter.format(new Date(`${date}T00:00:00`));
}

export function formatTime(timestamp: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, { timeStyle: "short" });

  return formatter.format(new Date(timestamp));
}

export function formatDateTime(timestamp: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

  return formatter.format(new Date(timestamp));
}

const minuteMs = 60_000;

const ageUnits = [
  { suffix: "y", ms: 365 * 24 * 60 * minuteMs },
  { suffix: "w", ms: 7 * 24 * 60 * minuteMs },
  { suffix: "d", ms: 24 * 60 * minuteMs },
  { suffix: "h", ms: 60 * minuteMs },
] as const;

export function formatAge(timestamp: string, now: number): string {
  const elapsed = Math.max(0, now - new Date(timestamp).getTime());

  for (const unit of ageUnits) {
    if (elapsed >= unit.ms) {
      return `${Math.floor(elapsed / unit.ms)}${unit.suffix}`;
    }
  }

  return `${Math.max(1, Math.floor(elapsed / minuteMs))}m`;
}

const byteUnits = ["B", "KB", "MB", "GB"];

export function formatBytes(bytes: number): string {
  let value = bytes;
  let unit = 0;

  while (value >= 1024 && unit < byteUnits.length - 1) {
    value /= 1024;
    unit += 1;
  }

  return `${unit === 0 || value >= 10 ? Math.round(value) : value.toFixed(1)} ${byteUnits[unit]}`;
}
