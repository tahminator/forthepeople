import type { Track } from "@/lib/spotify/models";
import { idFromUri } from "@/lib/spotify/models";

export type RepeatMode = "context" | "off" | "track";

export interface PlayerDevice {
  id: string;
  name: string;
  type: string;
  local: boolean;
  supportsVolume: boolean;
}

export interface Playback {
  track: Track | null;
  paused: boolean;
  positionMs: number;
  measuredAt: number;
  durationMs: number;
  shuffle: boolean;
  repeat: RepeatMode;
  contextUri: string | null;
  volume: number | null;
}

export type LocalStatus = "failed" | "loading" | "ready";

export interface PlayerSnapshot extends Playback {
  localStatus: LocalStatus;
  localDeviceId: string | null;
  localError: string | null;
  device: PlayerDevice | null;
}

export const idlePlayback: Playback = {
  track: null,
  paused: true,
  positionMs: 0,
  measuredAt: 0,
  durationMs: 0,
  shuffle: false,
  repeat: "off",
  contextUri: null,
  volume: null,
};

export const initialSnapshot: PlayerSnapshot = {
  ...idlePlayback,
  localStatus: "loading",
  localDeviceId: null,
  localError: null,
  device: null,
};

const repeatModes: RepeatMode[] = ["off", "context", "track"];

export function positionNow(playback: Playback): number {
  const elapsed = playback.paused ? 0 : performance.now() - playback.measuredAt;

  return Math.min(playback.positionMs + elapsed, playback.durationMs);
}

export function toRepeatMode(value: string): RepeatMode {
  return repeatModes.find((mode) => mode === value) ?? "off";
}

export function nextRepeat(mode: RepeatMode): RepeatMode {
  return repeatModes[(repeatModes.indexOf(mode) + 1) % repeatModes.length] ?? "off";
}

function sdkArtwork(images: Spotify.Image[]) {
  const sorted = [...images].toSorted((left, right) => (left.width ?? 0) - (right.width ?? 0));
  const large = sorted.at(-1)?.url ?? null;

  return { small: sorted.find(({ width }) => (width ?? 0) >= 200)?.url ?? large, large };
}

export function sdkTrack(track: Spotify.Track): Track {
  return {
    id: track.id,
    uri: track.uri,
    name: track.name,
    durationMs: track.duration_ms,
    explicit: false,
    playable: track.is_playable,
    artists: track.artists.map(({ name, uri }) => ({ id: idFromUri(uri), name })),
    album: {
      id: idFromUri(track.album.uri),
      name: track.album.name,
      artwork: sdkArtwork(track.album.images),
    },
  };
}

export function sdkPlayback(state: Spotify.PlaybackState): Omit<Playback, "volume"> {
  return {
    track: sdkTrack(state.track_window.current_track),
    paused: state.paused,
    positionMs: state.position,
    measuredAt: performance.now(),
    durationMs: state.duration,
    shuffle: state.shuffle,
    repeat: repeatModes[state.repeat_mode] ?? "off",
    contextUri: state.context.uri,
  };
}
