import { PlayButtons } from "@/app/_components/music/collection-header";
import { TrackList } from "@/app/_components/music/track-list";
import { MiniPlayerSpace } from "@/app/_components/player/mini-player";
import { countLabel } from "@/lib/format";
import { player } from "@/lib/player/player";
import { shuffled } from "@/lib/shuffled";
import type { Track } from "@/lib/spotify/models";

const longestQueue = 200;

function play(tracks: Track[]) {
  const playable = tracks.filter((track) => track.playable).slice(0, longestQueue);

  if (playable.length > 0) {
    void player.play({ uris: playable.map(({ uri }) => uri) }, playable[0]);
  }
}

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
          play(tracks);
        }}
        onShuffle={() => {
          play(shuffled(tracks));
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
