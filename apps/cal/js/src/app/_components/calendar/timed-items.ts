import { layoutTimed } from "@/lib/calendar-layout";
import type { TimedItem, TimedPlacement } from "@/lib/calendar-layout";
import { dayRange, eventRange, minutesIntoDay, overlaps, rangeMinutes } from "@/lib/calendar-time";
import { eventKey } from "@/lib/event-key";
import { TASK_MINUTES, taskKey, taskStart, tasksForDay } from "@/lib/tasks";
import type { Event, Task } from "@/lib/types/calendar";

export type GridItem = { kind: "event"; event: Event } | { kind: "task"; task: Task };

export function gridItemKey(item: GridItem): string {
  return item.kind === "event" ? eventKey(item.event) : taskKey(item.task);
}

function eventItems(events: readonly Event[], day: Date): TimedItem<GridItem>[] {
  const bounds = dayRange(day);
  const total = rangeMinutes(bounds);

  return events
    .filter((event) => !event.allDay && overlaps(eventRange(event), bounds))
    .map((event) => {
      const range = eventRange(event);
      const start = minutesIntoDay(range.start, day);
      const end =
        range.end.getTime() >= bounds.end.getTime() ? total : minutesIntoDay(range.end, day);

      return { item: { kind: "event", event }, start, end };
    });
}

function taskItems(tasks: readonly Task[], day: Date): TimedItem<GridItem>[] {
  return tasksForDay(tasks, day).flatMap((task) => {
    const instant = taskStart(task);

    if (instant === null) {
      return [];
    }

    const start = minutesIntoDay(instant, day);

    return [{ item: { kind: "task", task }, start, end: start + TASK_MINUTES }];
  });
}

export function timedForDay(
  events: readonly Event[],
  tasks: readonly Task[],
  day: Date,
): TimedPlacement<GridItem>[] {
  return layoutTimed([...eventItems(events, day), ...taskItems(tasks, day)]);
}

function scheduleOrder(item: GridItem): number {
  if (item.kind === "task") {
    return taskStart(item.task)?.getTime() ?? Number.POSITIVE_INFINITY;
  }

  return item.event.allDay ? Number.NEGATIVE_INFINITY : new Date(item.event.start).getTime();
}

export function scheduleItems(
  events: readonly Event[],
  tasks: readonly Task[],
  day: Date,
): GridItem[] {
  const items: GridItem[] = [
    ...events.map((event) => ({ kind: "event" as const, event })),
    ...tasksForDay(tasks, day).map((task) => ({ kind: "task" as const, task })),
  ];

  return items.toSorted((left, right) => {
    const before = scheduleOrder(left);
    const after = scheduleOrder(right);

    return before === after ? 0 : before - after;
  });
}
