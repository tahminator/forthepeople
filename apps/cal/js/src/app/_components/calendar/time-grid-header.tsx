import { cn } from "@forthepeople/ui/lib/utils";

import { allDaySpans, itemKey } from "@/app/_components/calendar/all-day-items";
import type { AllDayItem } from "@/app/_components/calendar/all-day-items";
import { EventChip } from "@/components/event-chip";
import { MoreTasksChip, TaskChip } from "@/components/task-chip";
import { formatDayOfMonth, formatWeekday } from "@/lib/calendar-format";
import { formatDateParam, isSameDay } from "@/lib/calendar-time";
import type { Event, Task } from "@/lib/types/calendar";

function AllDayChip({
  item,
  calendarColors,
  onSelectEvent,
}: {
  item: AllDayItem;
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
}) {
  if (item.kind === "task") {
    return <TaskChip task={item.task} interactive />;
  }

  if (item.kind === "more") {
    return <MoreTasksChip count={item.count} />;
  }

  return (
    <EventChip
      event={item.event}
      color={calendarColors.get(item.event.calendarId)}
      compact
      onClick={() => {
        onSelectEvent(item.event);
      }}
    />
  );
}

export function columnsStyle(count: number) {
  return { gridTemplateColumns: `repeat(${count}, minmax(0, 1fr))` };
}

export function DayHeaders({
  days,
  today,
  onSelectDay,
}: {
  days: readonly Date[];
  today: Date;
  onSelectDay?: ((day: Date) => void) | undefined;
}) {
  return (
    <div className="flex">
      <div className="w-14 shrink-0" />
      <div className="grid flex-1" style={columnsStyle(days.length)}>
        {days.map((day) => {
          const isToday = isSameDay(day, today);

          return (
            <button
              key={formatDateParam(day)}
              type="button"
              aria-label={day.toDateString()}
              disabled={onSelectDay === undefined}
              onClick={() => {
                onSelectDay?.(day);
              }}
              className="flex flex-col items-center gap-0.5 pt-1 pb-2 text-center outline-none"
            >
              <span
                className={cn(
                  "type-caption1 font-medium",
                  isToday ? "text-primary" : "text-muted-foreground",
                )}
              >
                {formatWeekday(day, days.length > 3 ? "narrow" : "short")}
              </span>
              <span
                className={cn(
                  "flex size-8 items-center justify-center rounded-full type-callout tabular-nums",
                  isToday ? "bg-primary font-semibold text-primary-foreground" : "text-foreground",
                )}
              >
                {formatDayOfMonth(day)}
              </span>
            </button>
          );
        })}
      </div>
    </div>
  );
}

export function AllDayStrip({
  days,
  events,
  tasks,
  calendarColors,
  onSelectEvent,
}: {
  days: readonly Date[];
  events: readonly Event[];
  tasks: readonly Task[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
}) {
  const spans = allDaySpans(events, tasks, days);

  return (
    <div className="flex min-h-6.5 pb-1.5">
      <div className="w-14 shrink-0" />
      <div className="grid flex-1 gap-0.5 px-px" style={columnsStyle(days.length)}>
        {spans.map((span) => (
          <div
            key={`${itemKey(span.item)}-${span.first}-${span.last}`}
            style={{
              gridColumn: `${span.first + 1} / ${span.last + 2}`,
              gridRow: span.row + 1,
            }}
          >
            <AllDayChip
              item={span.item}
              calendarColors={calendarColors}
              onSelectEvent={onSelectEvent}
            />
          </div>
        ))}
      </div>
    </div>
  );
}
