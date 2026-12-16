import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { QuickCreateSheet } from "@/app/_components/calendar/quick-create-sheet";
import { TimeGrid } from "@/app/_components/calendar/time-grid";
import { TimeGridSkeleton } from "@/components/skeletons";
import { viewDays, viewQuery } from "@/lib/calendar-views";
import type { CalendarView } from "@/lib/calendar-views";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useHorizontalSwipe } from "@/lib/hooks/use-horizontal-swipe";
import { useQuickCreate } from "@/lib/hooks/use-quick-create";
import { useEventsRange } from "@/lib/queries/events";

const errorTitles: Partial<Record<CalendarView, string>> = {
  day: "Couldn’t load day",
  threeDay: "Couldn’t load days",
  week: "Couldn’t load week",
};

export function TimeGridView({ view }: { view: CalendarView }) {
  const { date, today, step, openDay } = useFocusedDate();
  const cal = useCalendarState();
  const quick = useQuickCreate();
  const events = useEventsRange({ ...viewQuery(view, date), account: cal.scope.accountId });
  const swipe = useHorizontalSwipe(
    () => {
      step(view, 1);
    },
    () => {
      step(view, -1);
    },
  );

  return (
    <div {...swipe} className="flex flex-1 flex-col">
      <CalendarViewShell
        pending={events.isPending}
        error={events.error}
        hasData={events.data !== undefined}
        errorTitle={errorTitles[view] ?? "Couldn’t load events"}
        onRetry={events.refetch}
        skeleton={<TimeGridSkeleton />}
      >
        <TimeGrid
          days={viewDays(view, date)}
          events={events.data?.items ?? []}
          today={today}
          calendarColors={cal.calendarColors}
          draft={quick.draft}
          onSelectEvent={cal.openEvent}
          onSelectDay={view === "day" ? undefined : openDay}
          onSelectSlot={cal.canCompose ? quick.begin : undefined}
          onDraftChange={quick.setRange}
        />
      </CalendarViewShell>
      {quick.draft === null ? null : (
        <QuickCreateSheet
          draft={quick.draft}
          busy={quick.busy}
          onTitleChange={quick.setTitle}
          onCancel={quick.cancel}
          onSave={quick.save}
          onMoreOptions={() => {
            quick.openEditor(cal.backLabel);
          }}
        />
      )}
    </div>
  );
}
