import { LoadMoreSection } from "@forthepeople/ui/components/paged-list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";

import { ScheduleDaySection } from "@/app/_components/calendar/schedule-day-section";
import { formatDateParam } from "@/lib/calendar-time";
import type { DayGroup } from "@/lib/calendar-time";
import type { Task } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

interface ScheduleListProps {
  days: readonly DayGroup<Event>[];
  tasks: readonly Task[];
  today: Date;
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
  onLoadEarlier?: (() => void) | undefined;
  loadingEarlier?: boolean;
  hasMore?: boolean;
  loadingMore?: boolean;
  onLoadMore?: (() => Promise<unknown>) | undefined;
}

export function ScheduleList({
  days,
  tasks,
  today,
  calendarColors,
  onSelectEvent,
  onLoadEarlier,
  loadingEarlier = false,
  hasMore = false,
  loadingMore = false,
  onLoadMore,
}: ScheduleListProps) {
  return (
    <div className="flex flex-col gap-5">
      {onLoadEarlier === undefined ? null : (
        <div className="flex justify-center">
          <Button variant="secondary" size="sm" disabled={loadingEarlier} onClick={onLoadEarlier}>
            {loadingEarlier ? <Spinner /> : null}
            Earlier
          </Button>
        </div>
      )}

      {days.map((group) => (
        <ScheduleDaySection
          key={formatDateParam(group.day)}
          group={group}
          tasks={tasks}
          today={today}
          calendarColors={calendarColors}
          onSelectEvent={onSelectEvent}
        />
      ))}

      {hasMore && onLoadMore !== undefined ? (
        <LoadMoreSection loading={loadingMore} onLoadMore={onLoadMore} />
      ) : null}
    </div>
  );
}
