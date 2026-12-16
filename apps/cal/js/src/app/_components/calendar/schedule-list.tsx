import { ScheduleDaySection } from "@/app/_components/calendar/schedule-row";
import { LoadMoreButton } from "@/components/load-more-button";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { formatDateParam } from "@/lib/calendar-time";
import type { DayGroup } from "@/lib/calendar-time";
import type { Event } from "@/lib/types/calendar";

interface ScheduleListProps {
  days: readonly DayGroup<Event>[];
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
          today={today}
          calendarColors={calendarColors}
          onSelectEvent={onSelectEvent}
        />
      ))}

      {hasMore && onLoadMore !== undefined ? (
        <LoadMoreButton loading={loadingMore} onLoadMore={onLoadMore} />
      ) : null}
    </div>
  );
}
