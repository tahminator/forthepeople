import { ListMusicIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { PanelPage } from "@forthepeople/ui/components/page";

import { Artwork } from "@/app/_components/music/artwork";
import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";
import { TrackMenuButton } from "@/app/_components/music/track-menu";
import { usePlayerValue } from "@/lib/hooks/use-player";
import { useQueue } from "@/lib/queries/player";
import { artistNames } from "@/lib/spotify/models";
import type { Track } from "@/lib/spotify/models";

function QueueRow({ track }: { track: Track }) {
  return (
    <ListRow className="pr-1">
      <Artwork src={track.album?.artwork.small ?? null} kind="track" className="size-11" />
      <ListRowLabel title={track.name} subtitle={artistNames(track.artists)} />
      <TrackMenuButton track={track} />
    </ListRow>
  );
}

function withKeys(tracks: Track[]) {
  const seen = new Map<string, number>();

  return tracks.map((track) => {
    const count = (seen.get(track.uri) ?? 0) + 1;

    seen.set(track.uri, count);

    return { key: `${track.uri}-${String(count)}`, track };
  });
}

export function QueuePage() {
  const current = usePlayerValue((snapshot) => snapshot.track);
  const queue = useQueue(current?.uri ?? "");

  return (
    <PanelPage
      title="Up next"
      backLabel="Now playing"
      backTo="/player"
      query={queue}
      skeleton={<RowsSkeleton />}
      errorTitle="Couldn’t load the queue"
      isEmpty={(tracks) => tracks.length === 0}
      empty={
        <EmptyState
          icon={<ListMusicIcon />}
          title="Nothing up next"
          description="Songs you add to the queue show up here."
        />
      }
    >
      {(tracks) => (
        <ListSection label="Up next">
          {withKeys(tracks).map(({ key, track }) => (
            <QueueRow key={key} track={track} />
          ))}
        </ListSection>
      )}
    </PanelPage>
  );
}
