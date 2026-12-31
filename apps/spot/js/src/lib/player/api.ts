import { z } from "zod";

import { toRepeatMode } from "@/lib/player/state";
import type { Playback, PlayerDevice, RepeatMode } from "@/lib/player/state";
import { trackSchema } from "@/lib/spotify/models";
import type { Track } from "@/lib/spotify/models";
import { spotifyFind, spotifyGet, spotifySend } from "@/lib/spotify/request";

export interface PlayRequest {
  contextUri?: string;
  uris?: string[];
  position?: number;
  fromLikedSongs?: boolean;
}

const deviceSchema = z
  .object({
    id: z.string().nullish(),
    name: z.string(),
    type: z.string(),
    is_restricted: z.boolean().nullish(),
    is_active: z.boolean().nullish(),
    supports_volume: z.boolean().nullish(),
    volume_percent: z.number().nullish(),
  })
  .transform((device) => ({
    id: device.id ?? null,
    name: device.name,
    type: device.type,
    restricted: device.is_restricted === true,
    active: device.is_active === true,
    supportsVolume: device.supports_volume === true,
    volume: typeof device.volume_percent === "number" ? device.volume_percent / 100 : null,
  }));

const playerSchema = z.object({
  device: deviceSchema,
  repeat_state: z.string(),
  shuffle_state: z.boolean().nullish(),
  context: z.object({ uri: z.string() }).nullish(),
  progress_ms: z.number().nullish(),
  is_playing: z.boolean(),
  item: trackSchema.nullish(),
});

const queueSchema = z.object({
  currently_playing: trackSchema.nullish(),
  queue: z.array(trackSchema),
});

const devicesSchema = z.object({ devices: z.array(deviceSchema) });

export type Device = z.output<typeof deviceSchema>;

export interface RemotePlayback {
  device: PlayerDevice;
  playback: Playback;
}

export async function getPlayback(localDeviceId: string | null): Promise<RemotePlayback | null> {
  const state = await spotifyFind(playerSchema, "/me/player");

  if (state === null || state.device.id === null) {
    return null;
  }

  const { device, item } = state;

  return {
    device: {
      id: state.device.id,
      name: device.name,
      type: device.type,
      local: device.id === localDeviceId,
      supportsVolume: device.supportsVolume,
    },
    playback: {
      track: item ?? null,
      paused: !state.is_playing,
      positionMs: state.progress_ms ?? 0,
      measuredAt: performance.now(),
      durationMs: item?.durationMs ?? 0,
      shuffle: state.shuffle_state === true,
      repeat: toRepeatMode(state.repeat_state),
      contextUri: state.context?.uri ?? null,
      volume: device.volume,
    },
  };
}

export async function getDevices(signal: AbortSignal): Promise<Device[]> {
  const { devices } = await spotifyGet(devicesSchema, "/me/player/devices", { signal });

  return devices.toSorted((left, right) => left.name.localeCompare(right.name));
}

export async function getQueue(signal: AbortSignal): Promise<Track[]> {
  const found = await spotifyFind(queueSchema, "/me/player/queue", { signal });

  return found?.queue ?? [];
}

export function startPlayback(deviceId: string, request: PlayRequest): Promise<void> {
  return spotifySend("/me/player/play", {
    method: "PUT",
    query: { device_id: deviceId },
    body: {
      ...(request.contextUri === undefined ? {} : { context_uri: request.contextUri }),
      ...(request.uris === undefined ? {} : { uris: request.uris }),
      ...(request.position === undefined ? {} : { offset: { position: request.position } }),
      position_ms: 0,
    },
  });
}

export function resumePlayback(deviceId: string): Promise<void> {
  return spotifySend("/me/player/play", { method: "PUT", query: { device_id: deviceId } });
}

export function pausePlayback(deviceId: string): Promise<void> {
  return spotifySend("/me/player/pause", { method: "PUT", query: { device_id: deviceId } });
}

export function skipPlayback(deviceId: string, direction: "next" | "previous"): Promise<void> {
  return spotifySend(`/me/player/${direction}`, {
    method: "POST",
    query: { device_id: deviceId },
  });
}

export function seekPlayback(deviceId: string, positionMs: number): Promise<void> {
  return spotifySend("/me/player/seek", {
    method: "PUT",
    query: { device_id: deviceId, position_ms: Math.round(positionMs) },
  });
}

export function setPlaybackVolume(deviceId: string, volume: number): Promise<void> {
  return spotifySend("/me/player/volume", {
    method: "PUT",
    query: { device_id: deviceId, volume_percent: Math.round(volume * 100) },
  });
}

export function setPlaybackShuffle(deviceId: string, shuffle: boolean): Promise<void> {
  return spotifySend("/me/player/shuffle", {
    method: "PUT",
    query: { device_id: deviceId, state: String(shuffle) },
  });
}

export function setPlaybackRepeat(deviceId: string, repeat: RepeatMode): Promise<void> {
  return spotifySend("/me/player/repeat", {
    method: "PUT",
    query: { device_id: deviceId, state: repeat },
  });
}

export function transferPlayback(deviceId: string, play: boolean): Promise<void> {
  return spotifySend("/me/player", { method: "PUT", body: { device_ids: [deviceId], play } });
}

export function queueTrack(deviceId: string, uri: string): Promise<void> {
  return spotifySend("/me/player/queue", {
    method: "POST",
    query: { device_id: deviceId, uri },
  });
}
