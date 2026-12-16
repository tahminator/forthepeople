import { SearchIcon } from "lucide-react";

import { ScheduleEventRow } from "@/app/_components/calendar/schedule-row";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { LoadMoreButton } from "@/components/load-more-button";
import { DetailListSkeleton } from "@/components/skeletons";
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

  if (search.isPending) {
    return <DetailListSkeleton />;
  }

  if (search.isError) {
    return (
      <ErrorState title="Couldn’t search events" error={search.error} onRetry={search.refetch} />
    );
  }

  if (search.data.length === 0) {
    return (
      <EmptyState
        icon={<SearchIcon />}
        title="No matching events"
        description="Try another query or include past events."
      />
    );
  }

  return (
    <div className="flex flex-col gap-3">
      {search.data.map((event) => (
        <ScheduleEventRow
          key={event.id === "" ? event.externalId : event.id}
          event={event}
          day={new Date(event.start)}
          color={calendarColors.get(event.calendarId)}
          onSelect={onSelectEvent}
        />
      ))}
      {search.hasNextPage ? (
        <LoadMoreButton loading={search.isFetchingNextPage} onLoadMore={search.fetchNextPage} />
      ) : null}
    </div>
  );
}
