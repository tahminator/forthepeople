import { toast } from "sonner";

import { errorMessage, problemStatus, ProblemError } from "@forthepeople/ui/lib/errors";

import { delay } from "@/lib/delay";
import {
  pausePlayback,
  queueTrack,
  resumePlayback,
  seekPlayback,
  setPlaybackRepeat,
  setPlaybackShuffle,
  setPlaybackVolume,
  skipPlayback,
  startPlayback,
  transferPlayback,
} from "@/lib/player/api";
import type { PlayRequest } from "@/lib/player/api";
import { PlayerConnection } from "@/lib/player/connection";
import type { LocalPlayer } from "@/lib/player/local-player";
import { logPlay } from "@/lib/player/play-log";
import { nextRepeat, positionNow } from "@/lib/player/state";
import type { PlayerDevice } from "@/lib/player/state";
import type { Track } from "@/lib/spotify/models";

const playAttempts = 5;
const firstRetryMs = 250;

export class SpotPlayer extends PlayerConnection {
  async play(request: PlayRequest, preview?: Track): Promise<void> {
    this.local?.activate();

    if (preview !== undefined) {
      this.update({
        track: preview,
        paused: false,
        positionMs: 0,
        measuredAt: performance.now(),
        durationMs: preview.durationMs,
      });
    }

    await this.attempt(async () => {
      const deviceId = await this.targetDevice();

      await this.startNew(deviceId, request);
    });
  }

  async shuffleContext(contextUri: string): Promise<void> {
    this.local?.activate();
    await this.attempt(async () => {
      const deviceId = await this.targetDevice();

      if (this.snapshot.device === null) {
        await transferPlayback(deviceId, false);
      }

      await setPlaybackShuffle(deviceId, true);
      await this.startNew(deviceId, { contextUri });
    });
  }

  async toggle(): Promise<void> {
    const { device, paused, track } = this.snapshot;

    if (track === null) {
      return;
    }

    this.local?.activate();
    this.update({
      paused: !paused,
      positionMs: positionNow(this.snapshot),
      measuredAt: performance.now(),
    });
    await this.attempt(async () => {
      if (device?.local === true) {
        await this.local?.toggle();
      } else if (device === null) {
        await this.start(await this.targetDevice(), { uris: [track.uri] }, 1);
      } else {
        await (paused ? resumePlayback(device.id) : pausePlayback(device.id));
      }
    });
  }

  async skip(direction: "next" | "previous"): Promise<void> {
    this.local?.activate();
    await this.command(
      (local) => local.skip(direction),
      (device) => skipPlayback(device.id, direction),
    );
  }

  async seek(positionMs: number): Promise<void> {
    this.update({ positionMs, measuredAt: performance.now() });
    await this.command(
      (local) => local.seek(positionMs),
      (device) => seekPlayback(device.id, positionMs),
    );
  }

  async setVolume(volume: number): Promise<void> {
    this.update({ volume });
    await this.command(
      (local) => local.setVolume(volume),
      (device) => setPlaybackVolume(device.id, volume),
    );
  }

  async toggleShuffle(): Promise<void> {
    const shuffle = !this.snapshot.shuffle;

    this.update({ shuffle });
    await this.command(null, (device) => setPlaybackShuffle(device.id, shuffle));
  }

  async cycleRepeat(): Promise<void> {
    const repeat = nextRepeat(this.snapshot.repeat);

    this.update({ repeat });
    await this.command(null, (device) => setPlaybackRepeat(device.id, repeat));
  }

  async transferTo(target: PlayerDevice & { volume: number | null }): Promise<void> {
    const { volume, ...device } = target;

    if (device.local) {
      this.local?.activate();
    } else {
      this.update({ device, volume });
    }

    await this.attempt(() => transferPlayback(device.id, !this.snapshot.paused));
  }

  addToQueue(track: Track): Promise<boolean> {
    return this.attempt(async () => {
      await queueTrack(await this.targetDevice(), track.uri);
    });
  }

  private async command(
    onLocal: ((local: LocalPlayer) => Promise<void>) | null,
    onRemote: (device: PlayerDevice) => Promise<void>,
  ): Promise<void> {
    const { device } = this.snapshot;

    await this.attempt(async () => {
      if (device === null) {
        throw new ProblemError({ detail: "Play something first." }, null);
      }

      await (device.local && onLocal !== null && this.local !== null
        ? onLocal(this.local)
        : onRemote(device));
    });
  }

  private async attempt(run: () => Promise<void>): Promise<boolean> {
    try {
      await run();
      this.refreshSoon();

      return true;
    } catch (error) {
      toast.error(errorMessage(error));
      void this.refresh();

      return false;
    }
  }

  private async startNew(deviceId: string, request: PlayRequest): Promise<void> {
    const startedAt = Date.now();

    await this.start(deviceId, request, playAttempts);
    logPlay({ startedAt, likedUris: request.fromLikedSongs === true ? (request.uris ?? []) : [] });
  }

  private async start(deviceId: string, request: PlayRequest, attempts: number): Promise<void> {
    try {
      await startPlayback(deviceId, request);
    } catch (error) {
      if (problemStatus(error) !== 404 || attempts <= 1) {
        throw error;
      }

      await delay(firstRetryMs * 2 ** (playAttempts - attempts));
      await this.start(deviceId, request, attempts - 1);
    }
  }
}

export const player = new SpotPlayer();
