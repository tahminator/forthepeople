export function formatListTime(timestamp: string, now: number): string {
  const date = new Date(timestamp);
  const today = new Date(now);
  const sameDay = date.toDateString() === today.toDateString();

  const formatter = new Intl.DateTimeFormat(
    undefined,
    sameDay ? { timeStyle: "short" } : { month: "short", day: "numeric" },
  );

  return formatter.format(date);
}

export function formatMessageTime(timestamp: string, now: number): string {
  const date = new Date(timestamp);
  const today = new Date(now);
  const yesterday = new Date(now);

  yesterday.setDate(today.getDate() - 1);

  const time = new Intl.DateTimeFormat(undefined, { timeStyle: "short" }).format(date);

  if (date.toDateString() === today.toDateString()) {
    return time;
  }

  if (date.toDateString() === yesterday.toDateString()) {
    return `Yesterday, ${time}`;
  }

  const day = new Intl.DateTimeFormat(
    undefined,
    date.getFullYear() === today.getFullYear()
      ? { month: "short", day: "numeric" }
      : { month: "short", day: "numeric", year: "numeric" },
  ).format(date);

  return `${day}, ${time}`;
}
