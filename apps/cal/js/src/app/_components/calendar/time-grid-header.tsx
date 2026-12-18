import { cn } from "@forthepeople/ui/lib/utils";

import { eventKey } from "@/app/_components/calendar/time-grid-day";
import { EventChip } from "@/components/event-chip";
import { formatDayOfMonth, formatWeekday } from "@/lib/calendar-format";
import type { SpanPlacement } from "@/lib/calendar-layout";
import { formatDateParam, isSameDay } from "@/lib/calendar-time";
import type { Event } from "@/lib/types/calendar";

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
  spans,
  calendarColors,
  onSelectEvent,
}: {
  days: readonly Date[];
  spans: readonly SpanPlacement<Event>[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
}) {
  return (
    <div className="flex min-h-6.5 pb-1.5">
      <div className="w-14 shrink-0" />
      <div className="grid flex-1 gap-0.5 px-px" style={columnsStyle(days.length)}>
        {spans.map((span) => (
          <div
            key={`${eventKey(span.item)}-${span.first}-${span.last}`}
            style={{
              gridColumn: `${span.first + 1} / ${span.last + 2}`,
              gridRow: span.row + 1,
            }}
          >
            <EventChip
              event={span.item}
              color={calendarColors.get(span.item.calendarId)}
              compact
              onClick={() => {
                onSelectEvent(span.item);
              }}
            />
          </div>
        ))}
      </div>
    </div>
  );
}
