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
