import { useRef } from "react";

import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { DayColumn, busyForDay } from "@/app/_components/calendar/time-grid-day";
import type { DraftMinutes, MoveEventHandler } from "@/app/_components/calendar/time-grid-day";
import { AllDayStrip, DayHeaders, columnsStyle } from "@/app/_components/calendar/time-grid-header";
import { formatHour } from "@/lib/calendar-format";
import { hourHeightValue, layoutSpans, layoutTimed, minutesToOffset } from "@/lib/calendar-layout";
import type { SpanPlacement, TimedPlacement } from "@/lib/calendar-layout";
import {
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
import { useDraftDrag } from "@/lib/hooks/use-draft-drag";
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
  onSelectSlot?: ((start: Date, end?: Date) => void) | undefined;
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

  const gridRef = useRef<HTMLDivElement>(null);
  const beginDraftDrag = useDraftDrag(gridRef, {
    days,
    draft: draft ?? null,
    onCreate: (start, end) => {
      onSelectSlot?.(start, end);
    },
    onChange: (start, end) => {
      onDraftChange?.(start, end);
    },
  });
  const canDrag = onSelectSlot !== undefined && onDraftChange !== undefined;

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
        <div
          ref={gridRef}
          className="grid flex-1 border-r border-border/40"
          style={columnsStyle(days.length)}
        >
          {days.map((day) => (
            <DayColumn
              key={formatDateParam(day)}
              day={day}
              hours={hourMarks(day)}
              wide={days.length <= 3}
              placements={timedForDay(events, day)}
              nowMinutes={isSameDay(day, now) ? minutesIntoDay(now, day) : null}
              draft={draftForDay(draft, day)}
              busy={busyForDay(busy, day)}
              calendarColors={calendarColors}
              onSelectEvent={onSelectEvent}
              onSelectSlot={onSelectSlot}
              onMoveEvent={onMoveEvent}
              onDraftDragStart={canDrag ? beginDraftDrag : undefined}
            />
          ))}
        </div>
      </div>
    </div>
  );
}
