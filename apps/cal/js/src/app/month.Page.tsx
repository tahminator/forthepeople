import { useState } from "react";

import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { MonthGrid } from "@/app/_components/calendar/month-grid";
import { SwipePager } from "@/app/_components/calendar/swipe-pager";
import { MonthSkeleton } from "@/components/skeletons";
import { isSameMonth, rangeQuery, shiftDate, viewRange, weekStartDay } from "@/lib/calendar-time";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useEventsRange } from "@/lib/queries/events";

export function MonthPage() {
  const { date, today, setDate } = useFocusedDate();
  const cal = useCalendarState();
  const firstDay = weekStartDay();
  const [pickedDay, setPickedDay] = useState<Date | null>(null);
  const selectedDay = pickedDay !== null && isSameMonth(pickedDay, date) ? pickedDay : date;
  const range = viewRange("month", date, firstDay);
  const events = useEventsRange({ ...rangeQuery(range), account: cal.scope.accountId });
  const stepMonth = (direction: number) => {
    const next = shiftDate("month", date, direction);

    setDate(next);
    setPickedDay(next);
  };
  const currentEvents = events.data?.items ?? [];

  const renderMonth = (monthDate: Date, selected: Date) => (
    <MonthGrid
      monthDate={monthDate}
      selectedDay={selected}
      today={today}
      firstDay={firstDay}
      events={currentEvents}
      calendarColors={cal.calendarColors}
      onSelectDay={setPickedDay}
      onSelectEvent={cal.openEvent}
    />
  );

  const prevMonth = shiftDate("month", date, -1);
  const nextMonth = shiftDate("month", date, 1);

  return (
    <SwipePager
      onNext={() => {
        stepMonth(1);
      }}
      onPrev={() => {
        stepMonth(-1);
      }}
      className="gap-6"
      prev={renderMonth(prevMonth, prevMonth)}
      next={renderMonth(nextMonth, nextMonth)}
    >
      <CalendarViewShell
        pending={events.isPending}
        error={events.error}
        hasData={events.data !== undefined}
        errorTitle="Couldn’t load month"
        onRetry={events.refetch}
        skeleton={<MonthSkeleton />}
      >
        {renderMonth(date, selectedDay)}
      </CalendarViewShell>
    </SwipePager>
  );
}
