import { shiftDate } from "@/lib/calendar-time";
import type { CalendarView } from "@/lib/calendar-time";
import { viewQuery } from "@/lib/calendar-views";
import type { GuestChip } from "@/lib/guests";
import { useDwell } from "@/lib/hooks/use-dwell";
import { useGuestBusy } from "@/lib/hooks/use-guest-busy";
import { useViewTasks } from "@/lib/hooks/use-view-tasks";
import { useEventsRange } from "@/lib/queries/events";

const neighborDwellMs = 350;

interface ViewEventsScope {
  account: string | undefined;
  guests?: readonly GuestChip[] | undefined;
}

export function useViewEvents(
  view: CalendarView,
  date: Date,
  { account, guests = [] }: ViewEventsScope,
) {
  const current = viewQuery(view, date);
  const dwelled = useDwell(`${view}:${current.from}:${account ?? ""}`, neighborDwellMs);
  const events = useEventsRange({ ...current, account });
  const prev = useEventsRange({
    ...viewQuery(view, shiftDate(view, date, -1)),
    account,
    enabled: dwelled,
  });
  const next = useEventsRange({
    ...viewQuery(view, shiftDate(view, date, 1)),
    account,
    enabled: dwelled,
  });

  const busy = useGuestBusy(guests, current);
  const tasks = useViewTasks(account);

  return {
    events,
    busy,
    tasks,
    items: events.data?.items ?? [],
    prevItems: prev.data?.items ?? [],
    nextItems: next.data?.items ?? [],
  };
}
