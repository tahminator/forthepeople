import type { QueryState } from "@forthepeople/ui/components/query-content";

import { CollectionHeader, PlayButtons } from "@/app/_components/music/collection-header";
import { countLabel } from "@/lib/format";
import { playTracks, shuffleTracks } from "@/lib/player/play-tracks";
import { useLikedSongs } from "@/lib/queries/library";
import type { PagedList } from "@/lib/queries/paged";
import { useSpotifyStatus } from "@/lib/queries/spotify";
import type { TrackEntry } from "@/lib/spotify/models";

const blankLine = "\u00A0";

export function LikedSongsHeader({ songs }: { songs: QueryState<PagedList<TrackEntry>> }) {
  const owner = useSpotifyStatus().data?.account?.displayName;
  const everySong = useLikedSongs();
  const total = songs.data?.total;
  const tracks = everySong.data?.tracks ?? songs.data?.items.map(({ track }) => track) ?? [];

  return (
    <CollectionHeader
      title="Liked Songs"
      subtitle={owner ?? blankLine}
      details={total === undefined ? blankLine : countLabel(total, "song")}
      artwork={null}
      kind="liked"
    >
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
    </CollectionHeader>
  );
}
