import { useState } from "react";

import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { MonthGrid } from "@/app/_components/calendar/month-grid";
import { MonthSkeleton } from "@/components/skeletons";
import { periodTitle } from "@/lib/calendar-format";
import { isSameMonth, rangeQuery, shiftDate, viewRange, weekStartDay } from "@/lib/calendar-time";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useHorizontalSwipe } from "@/lib/hooks/use-horizontal-swipe";
import { useEventsRange } from "@/lib/queries/events";

export function MonthPage() {
  const { date, today, setDate } = useFocusedDate();
  const cal = useCalendarState();
  const firstDay = weekStartDay();
  const [pickedDay, setPickedDay] = useState<Date | null>(null);
  const selectedDay = pickedDay !== null && isSameMonth(pickedDay, date) ? pickedDay : date;
  const range = viewRange("month", date, firstDay);
  const events = useEventsRange({ ...rangeQuery(range), account: cal.scope.accountId });
  const goPrev = () => {
    const next = shiftDate("month", date, -1);

    setDate(next);
    setPickedDay(next);
  };
  const goNext = () => {
    const next = shiftDate("month", date, 1);

    setDate(next);
    setPickedDay(next);
  };
  const swipe = useHorizontalSwipe(goNext, goPrev);

  return (
    <div {...swipe} className="flex flex-1 flex-col gap-6">
      <CalendarViewShell
        title={periodTitle("month", date, { firstDay, today })}
        cal={cal}
        pending={events.isPending}
        error={events.error}
        hasData={events.data !== undefined}
        errorTitle="Couldn’t load month"
        onRetry={events.refetch}
        skeleton={<MonthSkeleton />}
        onPrev={goPrev}
        onNext={goNext}
      >
        <MonthGrid
          monthDate={date}
          selectedDay={selectedDay}
          today={today}
          firstDay={firstDay}
          events={events.data?.items ?? []}
          calendarColors={cal.calendarColors}
          onSelectDay={setPickedDay}
          onSelectEvent={cal.openEvent}
        />
      </CalendarViewShell>
    </div>
  );
}
