import { eventRange, isSameDay, startOfDay } from "@/lib/calendar-time";
import type { DayGroup, EventTiming } from "@/lib/calendar-time";

export function groupByStartDay<Item extends EventTiming>(
  events: readonly Item[],
): DayGroup<Item>[] {
  const groups: DayGroup<Item>[] = [];

  for (const event of events) {
    const day = startOfDay(eventRange(event).start);
    const last = groups.at(-1);

    if (last !== undefined && isSameDay(last.day, day)) {
      last.events.push(event);
    } else {
      groups.push({ day, events: [event] });
    }
  }

  return groups;
}
