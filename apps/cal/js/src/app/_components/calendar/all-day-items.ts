import { layoutSpans } from "@/lib/calendar-layout";
import type { SpanPlacement } from "@/lib/calendar-layout";
import { dayRange, eventRange, formatDateParam, overlaps } from "@/lib/calendar-time";
import { eventKey } from "@/lib/event-key";
import { taskKey, taskStart, tasksForDay } from "@/lib/tasks";
import type { Task } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

const maxDayTasks = 3;

export type AllDayItem =
  | { kind: "event"; event: Event }
  | { kind: "task"; task: Task }
  | { kind: "more"; day: Date; count: number };

export function itemKey(item: AllDayItem): string {
  if (item.kind === "event") {
    return eventKey(item.event);
  }

  return item.kind === "task" ? taskKey(item.task) : `more-${formatDateParam(item.day)}`;
}

function spanRange(event: Event, days: readonly Date[]): { first: number; last: number } | null {
  const range = eventRange(event);
  let first = -1;
  let last = -1;

  for (let index = 0; index < days.length; index += 1) {
    const day = days[index];

    if (day !== undefined && overlaps(range, dayRange(day))) {
      if (first === -1) {
        first = index;
      }

      last = index;
    }
  }

  return first === -1 ? null : { first, last };
}

function dayTaskItems(tasks: readonly Task[], day: Date): AllDayItem[] {
  const due = tasksForDay(tasks, day).filter((task) => taskStart(task) === null);
  const shown = due.length > maxDayTasks ? due.slice(0, maxDayTasks - 1) : due;
  const items: AllDayItem[] = shown.map((task) => ({ kind: "task", task }));

  return shown.length === due.length
    ? items
    : [...items, { kind: "more", day, count: due.length - shown.length }];
}

export function allDaySpans(
  events: readonly Event[],
  tasks: readonly Task[],
  days: readonly Date[],
): SpanPlacement<AllDayItem>[] {
  const eventItems = events
    .filter((event) => event.allDay)
    .flatMap((event) => {
      const span = spanRange(event, days);

      const item: AllDayItem = { kind: "event", event };

      return span === null ? [] : [{ item, first: span.first, last: span.last }];
    });
  const taskItems = days.flatMap((day, index) =>
    dayTaskItems(tasks, day).map((item) => ({ item, first: index, last: index })),
  );

  return layoutSpans([...eventItems, ...taskItems]);
}
