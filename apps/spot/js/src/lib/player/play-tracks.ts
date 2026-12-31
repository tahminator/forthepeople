import type { PlayRequest } from "@/lib/player/api";
import { player } from "@/lib/player/player";
import { shuffled } from "@/lib/shuffled";
import type { Track } from "@/lib/spotify/models";

type PlaySource = Pick<PlayRequest, "fromLikedSongs">;

export const longestQueue = 200;

export function playTracks(tracks: Track[], source: PlaySource = {}): void {
  const playable = tracks.filter((track) => track.playable).slice(0, longestQueue);

  if (playable.length > 0) {
    void player.play({ ...source, uris: playable.map(({ uri }) => uri) }, playable[0]);
  }
}

export function shuffleTracks(tracks: Track[], source: PlaySource = {}): void {
  playTracks(shuffled(tracks), source);
}
