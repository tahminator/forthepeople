import { SwipePager } from "@forthepeople/ui/components/swipe-pager";

import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { GridOverlays } from "@/app/_components/calendar/grid-overlays";
import { TimeGrid } from "@/app/_components/calendar/time-grid";
import { useQuickCreate } from "@/app/_components/quick-create-provider";
import { viewDays } from "@/lib/calendar-views";
import type { CalendarView } from "@/lib/calendar-views";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useReschedule } from "@/lib/hooks/use-reschedule";
import { useViewEvents } from "@/lib/hooks/use-view-events";

const errorTitles: Partial<Record<CalendarView, string>> = {
  day: "Couldn’t load day",
  threeDay: "Couldn’t load days",
  week: "Couldn’t load week",
};

const viewStepDays: Partial<Record<CalendarView, number>> = {
  week: 7,
  threeDay: 3,
};

export function TimeGridView({ view }: { view: CalendarView }) {
  const { date, today, step, openDay } = useFocusedDate();
  const cal = useCalendarState();
  const quick = useQuickCreate();
  const reschedule = useReschedule(cal.calendars);
  const {
    events,
    tasks,
    items: currentEvents,
    prevItems,
    nextItems,
    busy,
  } = useViewEvents(view, date, {
    account: cal.scope.accountId,
    guests: quick.draft?.form.requiredGuests,
  });

  const renderNeighbor = (direction: -1 | 1) => {
    const count = viewStepDays[view] ?? 1;
    const anchor = new Date(
      date.getFullYear(),
      date.getMonth(),
      date.getDate() + direction * count,
    );

    return (
      <TimeGrid
        days={viewDays(view, anchor)}
        events={direction === -1 ? prevItems : nextItems}
        tasks={tasks}
        today={today}
        calendarColors={cal.calendarColors}
        onSelectEvent={cal.openEvent}
      />
    );
  };

  return (
    <>
      <SwipePager
        onNext={() => {
          step(view, 1);
        }}
        onPrev={() => {
          step(view, -1);
        }}
        prev={renderNeighbor(-1)}
        next={renderNeighbor(1)}
      >
        <CalendarViewShell
          pending={false}
          error={events.error}
          hasData={events.data !== undefined}
          errorTitle={errorTitles[view] ?? "Couldn’t load events"}
          onRetry={events.refetch}
          skeleton={null}
        >
          <TimeGrid
            days={viewDays(view, date)}
            events={currentEvents}
            tasks={tasks}
            today={today}
            calendarColors={cal.calendarColors}
            draft={quick.gridDraft}
            busy={busy}
            onSelectEvent={cal.openEvent}
            onSelectDay={view === "day" ? undefined : openDay}
            onSelectSlot={cal.canCompose ? quick.begin : undefined}
            onDraftChange={quick.setRange}
            onMoveEvent={reschedule.handlerFor}
          />
        </CalendarViewShell>
      </SwipePager>
      <GridOverlays reschedule={reschedule} />
    </>
  );
}
