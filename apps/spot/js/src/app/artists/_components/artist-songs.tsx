import { PlayButtons } from "@/app/_components/music/collection-header";
import { ListSearch } from "@/app/_components/music/list-search";
import { NoMatches } from "@/app/_components/music/no-matches";
import { TrackList } from "@/app/_components/music/track-list";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { countLabel } from "@/lib/format";
import { useListFilter } from "@/lib/hooks/use-list-filter";
import { playTracks, shuffleTracks } from "@/lib/player/play-tracks";
import { arrangeSongs, songOrders } from "@/lib/song-list";
import type { Track } from "@/lib/spotify/models";

interface ArtistSongsProps {
  tracks: Track[];
  artist: string | undefined;
}

export function ArtistSongs({ tracks, artist }: ArtistSongsProps) {
  const count = countLabel(tracks.length, "song");
  const filter = useListFilter();
  const { shown, queue } = arrangeSongs(
    tracks.map((track, position) => ({ position, track })),
    filter,
  );

  return (
    <>
      <p className="-mt-5 truncate px-1 type-body text-muted-foreground">
        {artist === undefined ? count : `${count} by ${artist}`}
      </p>
      <PlayButtons
        onPlay={() => {
          playTracks(queue.map(({ track }) => track));
        }}
        onShuffle={() => {
          shuffleTracks(tracks);
        }}
      />
      <ListSearch filter={filter} label="Search these songs" orders={songOrders.artist}>
        {shown.length === 0 ? (
          <NoMatches />
        ) : (
          <TrackList label="Liked Songs" entries={shown} queue={queue} />
        )}
      </ListSearch>
      <MiniPlayerSpace />
    </>
  );
}
