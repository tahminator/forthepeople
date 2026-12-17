import { useRef } from "react";

import { useNow } from "@forthepeople/ui/lib/hooks/use-now";
import { cn } from "@forthepeople/ui/lib/utils";

import { DayColumn, busyForDay, eventKey } from "@/app/_components/calendar/time-grid-day";
import type { DraftMinutes, MoveEventHandler } from "@/app/_components/calendar/time-grid-day";
import { EventChip } from "@/components/event-chip";
import { formatDayOfMonth, formatHour, formatWeekday } from "@/lib/calendar-format";
import { hourHeightValue, layoutSpans, layoutTimed, minutesToOffset } from "@/lib/calendar-layout";
import type { SpanPlacement, TimedPlacement } from "@/lib/calendar-layout";
import {
  MINUTE_MS,
  dayRange,
  eventRange,
  formatDateParam,
  hourMarks,
  isSameDay,
  minutesIntoDay,
  overlaps,
  rangeMinutes,
} from "@/lib/calendar-time";
import type { DateRange } from "@/lib/calendar-time";
import { useScrollIntoViewOnce } from "@/lib/hooks/use-scroll-into-view-once";
import type { Event } from "@/lib/types/calendar";

const defaultScrollHour = 8;

interface TimeGridProps {
  days: readonly Date[];
  events: readonly Event[];
  today: Date;
  calendarColors: ReadonlyMap<string, string>;
  draft?: DateRange | null | undefined;
  busy?: Parameters<typeof busyForDay>[0];
  onSelectEvent: (event: Event) => void;
  onSelectDay?: ((day: Date) => void) | undefined;
  onSelectSlot?: ((start: Date) => void) | undefined;
  onDraftChange?: ((start: Date, end: Date) => void) | undefined;
  onMoveEvent?: ((event: Event) => MoveEventHandler | undefined) | undefined;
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

function draftForDay(draft: DateRange | null | undefined, day: Date): DraftMinutes | null {
  if (draft === null || draft === undefined || !overlaps(draft, dayRange(day))) {
    return null;
  }

  return { start: minutesIntoDay(draft.start, day), end: minutesIntoDay(draft.end, day) };
}

function columnsStyle(count: number) {
  return { gridTemplateColumns: `repeat(${count}, minmax(0, 1fr))` };
}

function DayHeaders({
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

function HourGutter({ hours }: { hours: readonly Date[] }) {
  return (
    <div className="relative w-14 shrink-0 select-none">
      {hours.map((hour, index) =>
        index === 0 ? null : (
          <span
            key={hour.getTime()}
            className="absolute right-2 -translate-y-1/2 type-caption1 whitespace-nowrap text-muted-foreground tabular-nums"
            style={{ top: `calc(var(--hour-height) * ${index})` }}
          >
            {formatHour(hour)}
          </span>
        ),
      )}
    </div>
  );
}

export function TimeGrid({
  days,
  events,
  today,
  calendarColors,
  draft,
  busy,
  onSelectEvent,
  onSelectDay,
  onSelectSlot,
  onDraftChange,
  onMoveEvent,
}: TimeGridProps) {
  const nowTimestamp = useNow();
  const anchorRef = useRef<HTMLDivElement>(null);
  const anchor = days[0] ?? today;
  const hours = hourMarks(anchor);
  const spans = allDaySpans(events, days);
  const now = new Date(nowTimestamp);
  const showsToday = days.some((day) => isSameDay(day, now));
  const scrollMinutes = showsToday ? minutesIntoDay(now, now) : defaultScrollHour * 60;

  useScrollIntoViewOnce(anchorRef, String(days.length));

  return (
    <div className="flex flex-col" style={{ "--hour-height": hourHeightValue() }}>
      <div className="sticky top-[calc(env(safe-area-inset-top)+3.375rem)] z-10 border-b bg-background before:pointer-events-none before:absolute before:inset-x-0 before:bottom-full before:h-2 before:bg-background">
        <DayHeaders days={days} today={today} onSelectDay={onSelectDay} />
        <AllDayStrip
          days={days}
          spans={spans}
          calendarColors={calendarColors}
          onSelectEvent={onSelectEvent}
        />
      </div>
      <div className="relative flex pt-3 pb-4">
        <div
          ref={anchorRef}
          aria-hidden="true"
          className="pointer-events-none absolute h-px w-px"
          style={{ top: `calc(${minutesToOffset(scrollMinutes)} + 0.75rem)` }}
        />
        <HourGutter hours={hours} />
        <div className="grid flex-1 border-r border-border/40" style={columnsStyle(days.length)}>
          {days.map((day) => {
            const bounds = dayRange(day);

            return (
              <DayColumn
                key={formatDateParam(day)}
                day={day}
                hours={hourMarks(day)}
                totalMinutes={rangeMinutes(bounds)}
                wide={days.length <= 3}
                placements={timedForDay(events, day)}
                nowMinutes={isSameDay(day, now) ? minutesIntoDay(now, day) : null}
                draft={draftForDay(draft, day)}
                busy={busyForDay(busy, day)}
                calendarColors={calendarColors}
                onSelectEvent={onSelectEvent}
                onSelectSlot={onSelectSlot}
                onMoveEvent={onMoveEvent}
                onDraftChange={
                  onDraftChange === undefined
                    ? undefined
                    : (start, end) => {
                        onDraftChange(
                          new Date(bounds.start.getTime() + start * MINUTE_MS),
                          new Date(bounds.start.getTime() + end * MINUTE_MS),
                        );
                      }
                }
              />
            );
          })}
        </div>
      </div>
    </div>
  );
}
