import { player } from "@/lib/player/player";
import { shuffled } from "@/lib/shuffled";
import type { Track } from "@/lib/spotify/models";

export const longestQueue = 200;

export function playTracks(tracks: Track[]): void {
  const playable = tracks.filter((track) => track.playable).slice(0, longestQueue);

  if (playable.length > 0) {
    void player.play({ uris: playable.map(({ uri }) => uri) }, playable[0]);
  }
}

export function shuffleTracks(tracks: Track[]): void {
  playTracks(shuffled(tracks));
}
