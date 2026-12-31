import type { ReactNode } from "react";

import { QueryContent } from "@forthepeople/ui/components/query-content";

import type { PagedQuery } from "@/app/_components/music/paged-content";
import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { TrackList } from "@/app/_components/music/track-list";
import type { TrackEntry } from "@/lib/spotify/models";

interface PagedTracksProps {
  query: PagedQuery<TrackEntry>;
  label: string;
  empty: ReactNode;
  contextUri?: string;
  queue?: TrackEntry[];
  numbered?: boolean;
  fromLikedSongs?: boolean;
}

export function PagedTracks({
  query,
  label,
  empty,
  contextUri,
  queue,
  numbered,
  fromLikedSongs = false,
}: PagedTracksProps) {
  return (
    <QueryContent
      query={query}
      skeleton={<RowsSkeleton leading={numbered === true ? "number" : "track"} />}
      errorTitle="Couldn’t load the songs"
      isEmpty={({ items }) => items.length === 0 && !query.hasNextPage}
      empty={empty}
    >
      {({ items }) => (
        <TrackList
          entries={items}
          label={label}
          fromLikedSongs={fromLikedSongs}
          {...(contextUri === undefined ? {} : { contextUri })}
          {...(queue === undefined ? {} : { queue })}
          {...(numbered === undefined ? {} : { numbered })}
          hasMore={query.hasNextPage}
          loadingMore={query.isFetchingNextPage}
          onLoadMore={query.fetchNextPage}
        />
      )}
    </QueryContent>
  );
}
