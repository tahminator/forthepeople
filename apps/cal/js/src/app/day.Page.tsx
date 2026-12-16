import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { TimeGrid } from "@/app/_components/calendar/time-grid";
import { TimeGridSkeleton } from "@/components/skeletons";
import { periodTitle } from "@/lib/calendar-format";
import { rangeQuery, shiftDate, viewRange } from "@/lib/calendar-time";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useHorizontalSwipe } from "@/lib/hooks/use-horizontal-swipe";
import { useEventsRange } from "@/lib/queries/events";

export function DayPage() {
  const { date, today, setDate } = useFocusedDate();
  const cal = useCalendarState();
  const range = viewRange("day", date, 0);
  const events = useEventsRange({ ...rangeQuery(range), account: cal.scope.accountId });
  const goPrev = () => {
    setDate(shiftDate("day", date, -1));
  };
  const goNext = () => {
    setDate(shiftDate("day", date, 1));
  };
  const swipe = useHorizontalSwipe(goNext, goPrev);

  return (
    <div {...swipe} className="flex flex-1 flex-col gap-6">
      <CalendarViewShell
        title={periodTitle("day", date, { today })}
        cal={cal}
        pending={events.isPending}
        error={events.error}
        hasData={events.data !== undefined}
        errorTitle="Couldn’t load day"
        onRetry={events.refetch}
        skeleton={<TimeGridSkeleton />}
        onPrev={goPrev}
        onNext={goNext}
      >
        <TimeGrid
          days={[date]}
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
