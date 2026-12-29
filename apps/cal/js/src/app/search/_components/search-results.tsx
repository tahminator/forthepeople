import { SearchIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { LoadMoreSection } from "@forthepeople/ui/components/paged-list-section";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { ScheduleDaySection } from "@/app/_components/calendar/schedule-day-section";
import { ScheduleSkeleton } from "@/components/skeletons";
import { formatDateParam, startOfDay } from "@/lib/calendar-time";
import { groupByStartDay } from "@/lib/day-groups";
import type { useEventSearch } from "@/lib/queries/search";
import type { Event } from "@/lib/types/api";

interface SearchResultsProps {
  active: boolean;
  search: ReturnType<typeof useEventSearch>;
  calendarColors: ReadonlyMap<string, string>;
  onSelectEvent: (event: Event) => void;
}

export function SearchResults({
  active,
  search,
  calendarColors,
  onSelectEvent,
}: SearchResultsProps) {
  if (!active) {
    return (
      <EmptyState
        icon={<SearchIcon />}
        title="Search events"
        description="Try keywords, with:person, calendar:name, has:meet, or is:invite."
      />
    );
  }

  return (
    <QueryContent
      query={search}
      skeleton={<ScheduleSkeleton />}
      errorTitle="Couldn’t search events"
      isEmpty={(events) => events.length === 0}
      empty={
        <EmptyState
          icon={<SearchIcon />}
          title="No matching events"
          description="Try another query or include past events."
        />
      }
    >
      {(events) => (
        <div className="flex flex-col gap-5">
          {groupByStartDay(events).map((group) => (
            <ScheduleDaySection
              key={formatDateParam(group.day)}
              group={group}
              today={startOfDay(new Date())}
              calendarColors={calendarColors}
              onSelectEvent={onSelectEvent}
            />
          ))}
          {search.hasNextPage ? (
            <LoadMoreSection
              loading={search.isFetchingNextPage}
              onLoadMore={search.fetchNextPage}
            />
          ) : null}
        </div>
      )}
    </QueryContent>
  );
}
