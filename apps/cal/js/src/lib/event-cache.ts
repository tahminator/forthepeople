import { createQueryCache } from "@forthepeople/platform/lib/query-cache";

export const bootCacheKey = "cal:boot";

export const eventCache = createQueryCache({
  dbName: "cal-event-cache",
  kinds: {
    range: { path: "/api/events", limit: 60, label: "Date ranges" },
    event: { path: "/api/events/{eventId}", limit: 300, label: "Events" },
    calendars: { path: "/api/calendars", limit: 1, label: "Calendar lists" },
    tasks: { path: "/api/tasks", limit: 1, label: "Task lists" },
  },
});

export function clearLocalData(): Promise<void> {
  globalThis.localStorage.removeItem(bootCacheKey);

  return eventCache.clearAll();
}
