import type { QueryState } from "@forthepeople/ui/components/query-content";

import { PlayButtons } from "@/app/_components/music/collection-header";
import { countLabel } from "@/lib/format";
import { playTracks, shuffleTracks } from "@/lib/player/play-tracks";
import { useLikedSongs } from "@/lib/queries/library";
import type { PagedList } from "@/lib/queries/paged";
import type { TrackEntry } from "@/lib/spotify/models";

export function LikedSongsHeader({ songs }: { songs: QueryState<PagedList<TrackEntry>> }) {
  const everySong = useLikedSongs();
  const total = songs.data?.total;
  const tracks = everySong.data?.tracks ?? songs.data?.items.map(({ track }) => track) ?? [];

  if (total === 0 || (total === undefined && songs.isError)) {
    return null;
  }

  return (
    <>
      <p className="-mt-5 px-1 type-body text-muted-foreground">
        {total === undefined ? "\u00A0" : countLabel(total, "song")}
      </p>
      <PlayButtons
        canPlay={tracks.length > 0}
        canShuffle={tracks.length > 0 && !everySong.isPending}
        onPlay={() => {
          playTracks(tracks, { fromLikedSongs: true });
        }}
        onShuffle={() => {
          shuffleTracks(tracks, { fromLikedSongs: true });
        }}
      />
    </>
  );
}
