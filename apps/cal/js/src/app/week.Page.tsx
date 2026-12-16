import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { TimeGrid } from "@/app/_components/calendar/time-grid";
import { TimeGridSkeleton } from "@/components/skeletons";
import { periodTitle } from "@/lib/calendar-format";
import { rangeQuery, shiftDate, viewRange, weekDays, weekStartDay } from "@/lib/calendar-time";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useHorizontalSwipe } from "@/lib/hooks/use-horizontal-swipe";
import { useEventsRange } from "@/lib/queries/events";

export function WeekPage() {
  const { date, today, setDate } = useFocusedDate();
  const cal = useCalendarState();
  const firstDay = weekStartDay();
  const range = viewRange("week", date, firstDay);
  const events = useEventsRange({ ...rangeQuery(range), account: cal.scope.accountId });
  const goPrev = () => {
    setDate(shiftDate("week", date, -1));
  };
  const goNext = () => {
    setDate(shiftDate("week", date, 1));
  };
  const swipe = useHorizontalSwipe(goNext, goPrev);

  return (
    <div {...swipe} className="flex flex-1 flex-col gap-6">
      <CalendarViewShell
        title={periodTitle("week", date, { firstDay, today })}
        cal={cal}
        pending={events.isPending}
        error={events.error}
        hasData={events.data !== undefined}
        errorTitle="Couldn’t load week"
        onRetry={events.refetch}
        skeleton={<TimeGridSkeleton />}
        onPrev={goPrev}
        onNext={goNext}
      >
        <TimeGrid
          days={weekDays(date, firstDay)}
          events={events.data?.items ?? []}
          today={today}
          calendarColors={cal.calendarColors}
          onSelectEvent={cal.openEvent}
          onSelectSlot={cal.composeAt}
        />
      </CalendarViewShell>
    </div>
  );
}
