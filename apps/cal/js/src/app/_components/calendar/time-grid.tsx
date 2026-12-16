import { DayColumn, eventKey } from "@/app/_components/calendar/time-grid-day";
import { EventChip } from "@/components/event-chip";
import { formatDayOfMonth, formatHour, formatWeekday } from "@/lib/calendar-format";
import { hourHeightValue, layoutSpans, layoutTimed } from "@/lib/calendar-layout";
import type { SpanPlacement, TimedPlacement } from "@/lib/calendar-layout";
import {
  addDays,
  dayRange,
  eventRange,
  formatDateParam,
  hourMarks,
  isSameDay,
  minutesIntoDay,
  overlaps,
  rangeMinutes,
} from "@/lib/calendar-time";
import { useNow } from "@/lib/hooks/use-now";
import type { Event } from "@/lib/types/calendar";
import { cn } from "@/lib/utils";

interface TimeGridProps {
  days: readonly Date[];
  events: readonly Event[];
  today: Date;
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
  onSelectSlot?: ((start: Date) => void) | undefined;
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

function allDaySpans(events: readonly Event[], days: readonly Date[]): SpanPlacement<Event>[] {
  const items = events
    .filter((event) => event.allDay)
    .flatMap((event) => {
      const span = spanRange(event, days);

      return span === null ? [] : [{ item: event, first: span.first, last: span.last }];
    });

  return layoutSpans(items);
}

function timedForDay(events: readonly Event[], day: Date): TimedPlacement<Event>[] {
  const bounds = dayRange(day);
  const total = rangeMinutes(bounds);
  const items = events
    .filter((event) => !event.allDay && overlaps(eventRange(event), bounds))
    .map((event) => {
      const range = eventRange(event);
      const start = minutesIntoDay(range.start, day);
      const end =
        range.end.getTime() >= bounds.end.getTime() ? total : minutesIntoDay(range.end, day);

      return { item: event, start, end };
    });

  return layoutTimed(items);
}

function DayHeaders({ days, today }: { days: readonly Date[]; today: Date }) {
  return (
    <div className="flex border-b border-border/60 bg-card/80 backdrop-blur-sm">
      <div className="w-12 shrink-0" />
      <div
        className="grid flex-1"
        style={{ gridTemplateColumns: `repeat(${days.length}, minmax(0, 1fr))` }}
      >
        {days.map((day) => {
          const isToday = isSameDay(day, today);

          return (
            <div
              key={formatDateParam(day)}
              className="flex flex-col items-center gap-0.5 py-2 text-center"
            >
              <span className="type-caption2 text-muted-foreground uppercase">
                {formatWeekday(day, "short")}
              </span>
              <span
                className={cn(
                  "flex size-7 items-center justify-center rounded-full type-subheadline font-semibold tabular-nums",
                  isToday ? "bg-primary text-primary-foreground" : "text-foreground",
                )}
              >
                {formatDayOfMonth(day)}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function AllDayStrip({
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
  if (spans.length === 0) {
    return null;
  }

  return (
    <div className="flex border-b border-border/60 bg-card/50 py-1.5">
      <div className="flex w-12 shrink-0 items-start justify-end pt-1 pr-2 type-caption2 text-muted-foreground">
        All day
      </div>
      <div
        className="grid flex-1 gap-1 px-1"
        style={{ gridTemplateColumns: `repeat(${days.length}, minmax(0, 1fr))` }}
      >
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

export function TimeGrid({
  days,
  events,
  today,
  calendarColors,
  onSelectEvent,
  onSelectSlot,
}: TimeGridProps) {
  const nowTimestamp = useNow();
  const anchor = days[0] ?? today;
  const hours = hourMarks(anchor);
  const spans = allDaySpans(events, days);
  const now = new Date(nowTimestamp);

  return (
    <div
      className="overflow-hidden rounded-[26px] bg-card"
      style={{ "--hour-height": hourHeightValue() }}
    >
      {days.length > 1 ? <DayHeaders days={days} today={today} /> : null}
      <AllDayStrip
        days={days}
        spans={spans}
        calendarColors={calendarColors}
        onSelectEvent={onSelectEvent}
      />
      <div className="flex overflow-y-auto pt-2">
        <div className="w-12 shrink-0 select-none">
          {hours.map((hour, index) => (
            <div
              key={hour.getTime()}
              className="relative pr-2 text-right"
              style={{ height: "var(--hour-height)" }}
            >
              {index === 0 ? null : (
                <span className="-top-2 right-2 type-caption2 text-muted-foreground tabular-nums">
                  {formatHour(addDays(hour, 0))}
                </span>
              )}
            </div>
          ))}
        </div>
        <div
          className="grid flex-1"
          style={{ gridTemplateColumns: `repeat(${days.length}, minmax(0, 1fr))` }}
        >
          {days.map((day) => (
            <DayColumn
              key={formatDateParam(day)}
              day={day}
              hours={hours}
              placements={timedForDay(events, day)}
              nowMinutes={isSameDay(day, now) ? minutesIntoDay(now, day) : null}
              calendarColors={calendarColors}
              onSelectEvent={onSelectEvent}
              onSelectSlot={onSelectSlot}
            />
          ))}
        </div>
      </div>
    </div>
  );
}
