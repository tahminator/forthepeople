import { toast } from "sonner";

import { ProblemError } from "@forthepeople/ui/lib/errors";

import { delay } from "@/lib/delay";
import { getPlayback } from "@/lib/player/api";
import { LocalPlayer, savedVolume } from "@/lib/player/local-player";
import { idlePlayback, initialSnapshot, sdkPlayback } from "@/lib/player/state";
import type { PlayerSnapshot } from "@/lib/player/state";

const readyTimeoutMs = 12_000;
const remotePollMs = 5000;
const idlePollMs = 30_000;
const settleMs = 600;

export class PlayerConnection {
  protected snapshot = initialSnapshot;
  private readonly listeners = new Set<() => void>();
  protected local: LocalPlayer | null = null;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private waiting = Promise.withResolvers<string>();
  private refreshes = 0;

  readonly subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);

    return () => {
      this.listeners.delete(listener);
    };
  };

  readonly getSnapshot = (): PlayerSnapshot => this.snapshot;

  connect(): void {
    this.update(initialSnapshot);
    this.waiting = Promise.withResolvers<string>();
    this.waiting.promise.catch(() => null);

    const local = new LocalPlayer({
      onReady: (deviceId) => {
        this.becomeReady(deviceId);
      },
      onOffline: () => {
        this.waiting = Promise.withResolvers<string>();
        this.waiting.promise.catch(() => null);
        this.update({ localStatus: "loading" });
      },
      onState: (state) => {
        this.applyLocalState(state);
      },
      onFatal: (message) => {
        this.waiting.reject(new ProblemError({ detail: message }, null));
        this.update({ localStatus: "failed", localError: message });
      },
      onError: (message) => {
        toast.error(message);
      },
    });

    this.local = local;
    local.open();
    document.addEventListener("visibilitychange", this.onVisible);
    void this.refresh();
  }

  close(): void {
    this.local?.close();
    this.local = null;
    this.refreshes += 1;
    clearTimeout(this.timer);
    document.removeEventListener("visibilitychange", this.onVisible);
    this.update(initialSnapshot);
  }

  async refresh(): Promise<void> {
    this.refreshes += 1;

    const run = this.refreshes;
    const found = await getPlayback(this.snapshot.localDeviceId).catch(() => ({
      device: this.snapshot.device,
      playback: null,
    }));

    if (run !== this.refreshes) {
      return;
    }

    if (found === null) {
      const { track } = this.snapshot;

      this.update({ ...idlePlayback, track, durationMs: track?.durationMs ?? 0, device: null });
    } else if (found.playback !== null) {
      const local = found.device.id === this.snapshot.localDeviceId;

      this.update({ ...found.playback, device: { ...found.device, local } });
    }

    this.schedule();
  }

  private readonly onVisible = (): void => {
    if (document.visibilityState === "visible" && this.snapshot.device?.local !== true) {
      void this.refresh();
    }
  };

  protected targetDevice(): Promise<string> {
    const { device, localDeviceId, localStatus } = this.snapshot;

    if (device !== null) {
      return Promise.resolve(device.id);
    }

    if (localStatus === "ready" && localDeviceId !== null) {
      return Promise.resolve(localDeviceId);
    }

    return Promise.race([
      this.waiting.promise,
      delay(readyTimeoutMs).then(() => {
        throw new ProblemError({ detail: "Spotify’s player isn’t ready yet. Try again." }, null);
      }),
    ]);
  }

  private becomeReady(deviceId: string): void {
    const { device } = this.snapshot;

    this.update({
      localStatus: "ready",
      localDeviceId: deviceId,
      localError: null,
      device: device === null ? null : { ...device, local: device.id === deviceId },
    });
    this.waiting.resolve(deviceId);
  }

  private applyLocalState(state: Spotify.PlaybackState | null): void {
    const { localDeviceId, device, volume } = this.snapshot;

    if (localDeviceId === null) {
      return;
    }

    if (state === null) {
      if (device?.local === true) {
        this.update({ device: null, paused: true });
        this.refreshSoon();
      }

      return;
    }

    this.refreshes += 1;
    clearTimeout(this.timer);
    this.update({
      ...sdkPlayback(state),
      volume: device?.local === true ? volume : savedVolume(),
      device: {
        id: localDeviceId,
        name: "This device",
        type: "Computer",
        local: true,
        supportsVolume: true,
      },
    });
  }

  protected refreshSoon(): void {
    clearTimeout(this.timer);

    if (this.snapshot.device?.local !== true) {
      this.timer = setTimeout(() => {
        void this.refresh();
      }, settleMs);
    }
  }

  private schedule(): void {
    const { device } = this.snapshot;

    clearTimeout(this.timer);

    if (this.local === null || device?.local === true) {
      return;
    }

    this.timer = setTimeout(
      () => {
        if (document.visibilityState === "visible") {
          void this.refresh();
        }
      },
      device === null ? idlePollMs : remotePollMs,
    );
  }

  protected update(change: Partial<PlayerSnapshot>): void {
    this.snapshot = { ...this.snapshot, ...change };

    for (const listener of this.listeners) {
      listener();
    }
  }
}
