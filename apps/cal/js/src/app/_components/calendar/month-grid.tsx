import { cn } from "@forthepeople/ui/lib/utils";

import { ScheduleDaySection } from "@/app/_components/calendar/schedule-day-section";
import { CalendarDot } from "@/components/calendar-dot";
import { EventChip } from "@/components/event-chip";
import { TaskChip, TaskDot } from "@/components/task-chip";
import { formatDayOfMonth, formatWeekday } from "@/lib/calendar-format";
import {
  eventsForDay,
  formatDateParam,
  isSameDay,
  isSameMonth,
  monthGrid,
} from "@/lib/calendar-time";
import { taskKey, tasksForDay } from "@/lib/tasks";
import type { Task } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

interface MonthGridProps {
  monthDate: Date;
  selectedDay: Date;
  today: Date;
  firstDay: number;
  events: readonly Event[];
  tasks: readonly Task[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectDay: (day: Date) => void;
  onSelectEvent: (event: Event) => void;
}

const maxVisibleChips = 3;

function eventKey(event: Event): string {
  return event.id === "" ? event.externalId : event.id;
}

function DayMarks({
  dayEvents,
  dayTasks,
  calendarColors,
}: {
  dayEvents: readonly Event[];
  dayTasks: readonly Task[];
  calendarColors: ReadonlyMap<string, string>;
}) {
  const shown = dayEvents.slice(0, maxVisibleChips);
  const shownTasks = dayTasks.slice(0, maxVisibleChips - shown.length);
  const overflow = dayEvents.length + dayTasks.length - shown.length - shownTasks.length;

  return (
    <>
      <div className="flex items-center gap-1 sm:hidden">
        {shown.map((event) => (
          <CalendarDot
            key={eventKey(event)}
            color={calendarColors.get(event.calendarId)}
            className="size-1.5"
          />
        ))}
        {shownTasks.map((task) => (
          <TaskDot key={taskKey(task)} task={task} />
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
        {shownTasks.map((task) => (
          <TaskChip key={taskKey(task)} task={task} />
        ))}
        {overflow > 0 ? (
          <span className="px-1 type-caption2 text-muted-foreground">+{overflow}</span>
        ) : null}
      </div>
    </>
  );
}

function DayCell({
  day,
  monthDate,
  selectedDay,
  today,
  dayEvents,
  dayTasks,
  calendarColors,
  onSelectDay,
}: {
  day: Date;
  monthDate: Date;
  selectedDay: Date;
  today: Date;
  dayEvents: readonly Event[];
  dayTasks: readonly Task[];
  calendarColors: ReadonlyMap<string, string>;
  onSelectDay: (day: Date) => void;
}) {
  const inMonth = isSameMonth(day, monthDate);
  const selected = isSameDay(day, selectedDay);
  const isToday = isSameDay(day, today);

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

      <DayMarks dayEvents={dayEvents} dayTasks={dayTasks} calendarColors={calendarColors} />
    </button>
  );
}

export function MonthGrid({
  monthDate,
  selectedDay,
  today,
  firstDay,
  events,
  tasks,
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
              dayTasks={tasksForDay(tasks, day)}
              calendarColors={calendarColors}
              onSelectDay={onSelectDay}
            />
          ))}
        </div>
      </div>

      <ScheduleDaySection
        group={{ day: selectedDay, events: selectedEvents }}
        tasks={tasks}
        today={today}
        calendarColors={calendarColors}
        onSelectEvent={onSelectEvent}
      />
    </div>
  );
}
