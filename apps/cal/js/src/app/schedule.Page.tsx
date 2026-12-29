import { useState } from "react";

import { CalendarViewShell } from "@/app/_components/calendar/calendar-view-shell";
import { NoAccountsState } from "@/app/_components/calendar/no-accounts-state";
import { ScheduleList } from "@/app/_components/calendar/schedule-list";
import { UpNextCard } from "@/app/_components/calendar/up-next-card";
import { ScheduleSkeleton } from "@/components/skeletons";
import { SCHEDULE_PAGE_DAYS, addDays } from "@/lib/calendar-time";
import { useCalendarState } from "@/lib/hooks/use-calendar-state";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useScheduleDays } from "@/lib/hooks/use-schedule-days";

export function SchedulePage() {
  const { date, today, hasCustomDate } = useFocusedDate();
  const cal = useCalendarState();
  const [span, setSpan] = useState({ past: 0, future: SCHEDULE_PAGE_DAYS });

  const range = { start: addDays(date, -span.past), end: addDays(date, span.future) };
  const { events, tasks, days } = useScheduleDays(range, cal.scope.accountId);

  return (
    <CalendarViewShell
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
        <>
          {hasCustomDate ? null : (
            <UpNextCard
              events={events.data?.items ?? []}
              calendarColors={cal.calendarColors}
              onSelectEvent={cal.openEvent}
            />
          )}
          <ScheduleList
            days={days}
            tasks={tasks}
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
        </>
      )}
    </CalendarViewShell>
  );
}
