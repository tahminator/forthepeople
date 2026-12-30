import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";

import { TrackRow } from "@/app/_components/music/track-row";
import type { PlayRequest } from "@/lib/player/api";
import { player } from "@/lib/player/player";
import type { TrackEntry } from "@/lib/spotify/models";

const longestQueue = 200;

interface TrackListProps {
  entries: TrackEntry[];
  label: string;
  header?: string;
  contextUri?: string;
  numbered?: boolean;
  hasMore?: boolean;
  loadingMore?: boolean;
  onLoadMore?: () => Promise<unknown>;
}

const noMore = () => Promise.resolve();

function playRequest(entries: TrackEntry[], index: number, contextUri?: string): PlayRequest {
  if (contextUri !== undefined) {
    return { contextUri, position: entries[index]?.position ?? 0 };
  }

  const uris = entries
    .slice(index)
    .filter(({ track }) => track.playable)
    .map(({ track }) => track.uri);

  return { uris: uris.slice(0, longestQueue) };
}

export function TrackList({
  entries,
  label,
  header,
  contextUri,
  numbered = false,
  hasMore = false,
  loadingMore = false,
  onLoadMore = noMore,
}: TrackListProps) {
  return (
    <PagedListSection
      header={header}
      label={label}
      hasMore={hasMore}
      loadingMore={loadingMore}
      onLoadMore={onLoadMore}
      autoLoad
    >
      {entries.map(({ position, track }, index) => (
        <TrackRow
          key={`${String(position)}-${track.uri}`}
          track={track}
          leading={numbered ? position + 1 : undefined}
          onPlay={() => {
            void player.play(playRequest(entries, index, contextUri), track);
          }}
        />
      ))}
    </PagedListSection>
  );
}
