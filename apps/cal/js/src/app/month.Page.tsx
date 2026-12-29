import { SwipePager } from "@forthepeople/ui/components/swipe-pager";

import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { MonthGrid } from "@/app/_components/calendar/month-grid";
import { shiftDate, weekStartDay } from "@/lib/calendar-time";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useViewEvents } from "@/lib/hooks/use-view-events";

export function MonthPage() {
  const { date, today, setDate } = useFocusedDate();
  const cal = useCalendarState();
  const firstDay = weekStartDay();
  const { events, tasks, items, prevItems, nextItems } = useViewEvents("month", date, {
    account: cal.scope.accountId,
  });
  const stepMonth = (direction: number) => {
    const next = shiftDate("month", date, direction);

    setDate(next);
  };
  const renderMonth = (monthDate: Date, selected: Date, monthEvents: typeof items) => (
    <MonthGrid
      monthDate={monthDate}
      selectedDay={selected}
      today={today}
      firstDay={firstDay}
      events={monthEvents}
      tasks={tasks}
      calendarColors={cal.calendarColors}
      onSelectDay={setDate}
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
      prev={renderMonth(prevMonth, prevMonth, prevItems)}
      next={renderMonth(nextMonth, nextMonth, nextItems)}
    >
      <CalendarViewShell
        pending={false}
        error={events.error}
        hasData={events.data !== undefined}
        errorTitle="Couldn’t load month"
        onRetry={events.refetch}
        skeleton={null}
      >
        {renderMonth(date, date, items)}
      </CalendarViewShell>
    </SwipePager>
  );
}
