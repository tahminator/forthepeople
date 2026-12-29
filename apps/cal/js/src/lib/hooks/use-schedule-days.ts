import { formatDateParam, isSameDay, rangeQuery, scheduleDays } from "@/lib/calendar-time";
import type { DateRange } from "@/lib/calendar-time";
import { useFocusedDate } from "@/lib/hooks/use-focused-date";
import { useViewTasks } from "@/lib/hooks/use-view-tasks";
import { useEventsRange } from "@/lib/queries/events";

export function useScheduleDays(range: DateRange, accountId: string | undefined) {
  const { today } = useFocusedDate();
  const tasks = useViewTasks(accountId);
  const events = useEventsRange({ ...rangeQuery(range), account: accountId });
  const taskDays = new Set(tasks.map((task) => task.due));

  return {
    events,
    tasks,
    days: scheduleDays(
      events.data?.items ?? [],
      range,
      (day) => isSameDay(day, today) || taskDays.has(formatDateParam(day)),
    ),
  };
}
