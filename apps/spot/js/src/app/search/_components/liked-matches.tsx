import { TrackList } from "@/app/_components/music/track-list";
import type { Track } from "@/lib/spotify/models";

const header = "Your liked songs";

export function LikedMatches({ tracks }: { tracks: Track[] }) {
  return tracks.length === 0 ? null : (
    <TrackList
      label={header}
      header={header}
      entries={tracks.map((track, position) => ({ position, track }))}
    />
  );
}
