import { useState } from "react";

import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { NoAccountsState } from "@/app/_components/calendar/no-accounts-state";
import { ScheduleList } from "@/app/_components/calendar/schedule-list";
import { ScheduleSkeleton } from "@/components/skeletons";
import { periodTitle } from "@/lib/calendar-format";
import { SCHEDULE_PAGE_DAYS, addDays, rangeQuery, scheduleDays } from "@/lib/calendar-time";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useEventsRange } from "@/lib/queries/events";

export function SchedulePage() {
  const { date, today } = useFocusedDate();
  const cal = useCalendarState();
  const [span, setSpan] = useState({ past: 0, future: SCHEDULE_PAGE_DAYS });

  const range = { start: addDays(date, -span.past), end: addDays(date, span.future) };
  const events = useEventsRange({ ...rangeQuery(range), account: cal.scope.accountId });
  const days = scheduleDays(events.data?.items ?? [], range, today);

  return (
    <CalendarViewShell
      title={periodTitle("schedule", date, { today })}
      cal={cal}
      pending={events.isPending}
      error={events.error}
      hasData={events.data !== undefined}
      errorTitle="Couldn’t load schedule"
      onRetry={events.refetch}
      skeleton={<ScheduleSkeleton />}
    >
      {cal.accounts.length === 0 ? (
        <NoAccountsState />
      ) : (
        <ScheduleList
          days={days}
          today={today}
          calendarColors={cal.calendarColors}
          onSelectEvent={cal.openEvent}
          onLoadEarlier={() => {
            setSpan((prev) => ({ ...prev, past: prev.past + SCHEDULE_PAGE_DAYS }));
          }}
          loadingEarlier={events.isFetching}
          hasMore
          loadingMore={events.isFetching}
          onLoadMore={() => {
            setSpan((prev) => ({ ...prev, future: prev.future + SCHEDULE_PAGE_DAYS }));

            return Promise.resolve();
          }}
        />
      )}
    </CalendarViewShell>
  );
}
