import { cn } from "@forthepeople/ui/lib/utils";

import { ScheduleDaySection } from "@/app/_components/calendar/schedule-row";
import { CalendarDot } from "@/components/calendar-dot";
import { EventChip } from "@/components/event-chip";
import { formatDayOfMonth, formatWeekday } from "@/lib/calendar-format";
import {
  eventsForDay,
  formatDateParam,
  isSameDay,
  isSameMonth,
  monthGrid,
} from "@/lib/calendar-time";
import type { Event } from "@/lib/types/calendar";

interface MonthGridProps {
  monthDate: Date;
  selectedDay: Date;
  today: Date;
  firstDay: number;
  events: readonly Event[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectDay: (day: Date) => void;
  onSelectEvent: (event: Event) => void;
}

const maxVisibleChips = 3;

function eventKey(event: Event): string {
  return event.id === "" ? event.externalId : event.id;
}

function DayCell({
  day,
  monthDate,
  selectedDay,
  today,
  dayEvents,
  calendarColors,
  onSelectDay,
}: {
  day: Date;
  monthDate: Date;
  selectedDay: Date;
  today: Date;
  dayEvents: readonly Event[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectDay: (day: Date) => void;
}) {
  const inMonth = isSameMonth(day, monthDate);
  const selected = isSameDay(day, selectedDay);
  const isToday = isSameDay(day, today);
  const shown = dayEvents.slice(0, maxVisibleChips);
  const overflow = dayEvents.length - shown.length;

  return (
    <button
      type="button"
      onClick={() => {
        onSelectDay(day);
      }}
      aria-pressed={selected}
      className={cn(
        "flex min-h-14 flex-col items-center gap-1 border-t border-r border-border/40 p-1 text-left transition-colors last:border-r-0 sm:min-h-24 sm:items-stretch",
        selected ? "bg-accent" : "hover:bg-accent/50",
        !inMonth && "text-muted-foreground",
      )}
    >
      <span
        className={cn(
          "flex size-6 items-center justify-center self-center rounded-full type-caption1 font-medium tabular-nums sm:self-start",
          isToday && "bg-primary font-semibold text-primary-foreground",
          !isToday && selected && "ring-1 ring-primary",
        )}
      >
        {formatDayOfMonth(day)}
      </span>

      <div className="flex items-center gap-1 sm:hidden">
        {shown.map((event) => (
          <CalendarDot
            key={eventKey(event)}
            color={calendarColors.get(event.calendarId)}
            className="size-1.5"
          />
        ))}
        {overflow > 0 ? (
          <span className="type-caption2 text-muted-foreground">+{overflow}</span>
        ) : null}
      </div>

      <div className="hidden flex-col gap-0.5 sm:flex">
        {shown.map((event) => (
          <EventChip
            key={eventKey(event)}
            event={event}
            color={calendarColors.get(event.calendarId)}
            compact
          />
        ))}
        {overflow > 0 ? (
          <span className="px-1 type-caption2 text-muted-foreground">+{overflow}</span>
        ) : null}
      </div>
    </button>
  );
}

export function MonthGrid({
  monthDate,
  selectedDay,
  today,
  firstDay,
  events,
  calendarColors,
  onSelectDay,
  onSelectEvent,
}: MonthGridProps) {
  const weeks = monthGrid(monthDate, firstDay);
  const headerDays = weeks[0] ?? [];
  const selectedEvents = eventsForDay(events, selectedDay);

  return (
    <div className="flex flex-col gap-5">
      <div className="overflow-hidden rounded-[26px] bg-card">
        <div className="grid grid-cols-7 py-2 text-center">
          {headerDays.map((day) => (
            <span
              key={formatDateParam(day)}
              className="type-caption2 font-medium text-muted-foreground uppercase"
            >
              {formatWeekday(day, "short")}
            </span>
          ))}
        </div>

        <div className="grid grid-cols-7">
          {weeks.flat().map((day) => (
            <DayCell
              key={formatDateParam(day)}
              day={day}
              monthDate={monthDate}
              selectedDay={selectedDay}
              today={today}
              dayEvents={eventsForDay(events, day)}
              calendarColors={calendarColors}
              onSelectDay={onSelectDay}
            />
          ))}
        </div>
      </div>

      <ScheduleDaySection
        group={{ day: selectedDay, events: selectedEvents }}
        today={today}
        calendarColors={calendarColors}
        onSelectEvent={onSelectEvent}
      />
    </div>
  );
}
