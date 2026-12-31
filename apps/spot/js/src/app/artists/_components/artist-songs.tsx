import { PlayButtons } from "@/app/_components/music/collection-header";
import { TrackList } from "@/app/_components/music/track-list";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { countLabel } from "@/lib/format";
import { playTracks, shuffleTracks } from "@/lib/player/play-tracks";
import type { Track } from "@/lib/spotify/models";

interface ArtistSongsProps {
  tracks: Track[];
  artist: string | undefined;
}

export function ArtistSongs({ tracks, artist }: ArtistSongsProps) {
  const count = countLabel(tracks.length, "song");

  return (
    <>
      <p className="-mt-5 truncate px-1 type-body text-muted-foreground">
        {artist === undefined ? count : `${count} by ${artist}`}
      </p>
      <PlayButtons
        onPlay={() => {
          playTracks(tracks);
        }}
        onShuffle={() => {
          shuffleTracks(tracks);
        }}
      />
      <TrackList
        label="Liked Songs"
        entries={tracks.map((track, position) => ({ position, track }))}
      />
      <MiniPlayerSpace />
    </>
  );
}
