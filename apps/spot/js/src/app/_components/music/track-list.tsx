import { useRef } from "react";
import type { ReactNode } from "react";

import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";

import { TrackRow } from "@/app/_components/music/track-row";
import { useVisibleRows } from "@/lib/hooks/use-visible-rows";
import type { PlayRequest } from "@/lib/player/api";
import { longestQueue } from "@/lib/player/play-tracks";
import { player } from "@/lib/player/player";
import type { TrackEntry } from "@/lib/spotify/models";

interface TrackListProps {
  entries: TrackEntry[];
  label: string;
  header?: ReactNode;
  contextUri?: string;
  queue?: TrackEntry[];
  numbered?: boolean;
  fromLikedSongs?: boolean;
  hasMore?: boolean;
  loadingMore?: boolean;
  onLoadMore?: () => Promise<unknown>;
  autoLoad?: boolean;
}

const noMore = () => Promise.resolve();

function playRequest(queue: TrackEntry[], entry: TrackEntry, contextUri?: string): PlayRequest {
  if (contextUri !== undefined) {
    return { contextUri, position: entry.position };
  }

  const uris = queue
    .slice(queue.indexOf(entry))
    .filter(({ track }) => track.playable)
    .map(({ track }) => track.uri);

  return { uris: uris.slice(0, longestQueue) };
}

export function TrackList({
  entries,
  label,
  header,
  contextUri,
  queue = entries,
  numbered = false,
  fromLikedSongs = false,
  hasMore = false,
  loadingMore = false,
  onLoadMore = noMore,
  autoLoad = true,
}: TrackListProps) {
  const listRef = useRef<HTMLDivElement>(null);
  const { first, last, before, after } = useVisibleRows(listRef, entries.length);
  return (
    <div ref={listRef}>
      <PagedListSection
        header={header}
        label={label}
        hasMore={hasMore}
        loadingMore={loadingMore}
        onLoadMore={onLoadMore}
        autoLoad={autoLoad}
        loadedCount={entries.length}
      >
        {before === 0 ? null : <li aria-hidden="true" style={{ height: before }} />}
        {entries.slice(first, last).map((entry) => (
          <TrackRow
            key={`${String(entry.position)}-${entry.track.uri}`}
            track={entry.track}
            leading={numbered ? entry.position + 1 : undefined}
            onPlay={() => {
              void player.play(
                { ...playRequest(queue, entry, contextUri), fromLikedSongs },
                entry.track,
              );
            }}
          />
        ))}
        {after === 0 ? null : <li aria-hidden="true" style={{ height: after }} />}
      </PagedListSection>
    </div>
  );
}
