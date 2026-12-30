import { errorMessage } from "@forthepeople/ui/lib/errors";

import { getAccessToken, playTrack } from "@/lib/api";
import { detectDrm } from "@/lib/drm";
import { loadSdk } from "@/lib/sdk";

const readyTimeoutMs = 20_000;
const startTimeoutMs = 20_000;
const pollMs = 500;

const sdkErrors = [
  "initialization_error",
  "authentication_error",
  "account_error",
  "playback_error",
] as const;

export interface Song {
  title: string;
  artist: string;
  artwork: string | null;
  durationMs: number;
  positionMs: number;
  paused: boolean;
}

export interface PlaybackSnapshot {
  drm: string | null | undefined;
  sdkMs: number | null;
  readyMs: number | null;
  acceptedMs: number | null;
  soundMs: number | null;
  furthestMs: number;
  starting: boolean;
  song: Song | null;
  errors: string[];
}

const initial: PlaybackSnapshot = {
  drm: undefined,
  sdkMs: null,
  readyMs: null,
  acceptedMs: null,
  soundMs: null,
  furthestMs: 0,
  starting: false,
  song: null,
  errors: [],
};

function toSong(state: Spotify.PlaybackState): Song {
  const track = state.track_window.current_track;

  return {
    title: track.name,
    artist: track.artists.map((artist) => artist.name).join(", "),
    artwork: track.album.images[0]?.url ?? null,
    durationMs: state.duration,
    positionMs: state.position,
    paused: state.paused,
  };
}

export class PlaybackTest {
  private snapshot = initial;
  private readonly listeners = new Set<() => void>();
  private connectedAt = 0;
  private startedAt = 0;
  private deviceId: string | null = null;
  private player: Spotify.Player | null = null;
  private poll: ReturnType<typeof setInterval> | undefined;
  private deadline: ReturnType<typeof setTimeout> | undefined;
  private closed = false;

  readonly subscribe = (listener: () => void): (() => void) => {
    this.listeners.add(listener);

    return () => {
      this.listeners.delete(listener);
    };
  };

  readonly getSnapshot = (): PlaybackSnapshot => this.snapshot;

  connect(): void {
    this.closed = false;
    this.connectedAt = performance.now();
    void this.checkDrm();

    loadSdk({
      onReady: () => {
        if (!this.closed && this.player === null) {
          this.update({ sdkMs: performance.now() - this.connectedAt });
          this.openPlayer();
        }
      },
      onError: () => {
        this.fail("Couldn’t load Spotify’s player. Check your connection.");
      },
    });
  }

  close(): void {
    this.closed = true;
    clearInterval(this.poll);
    clearTimeout(this.deadline);
    this.player?.disconnect();
    this.player = null;
    this.deviceId = null;
  }

  async play(track: string): Promise<void> {
    if (this.player === null || this.deviceId === null) {
      return;
    }

    this.startedAt = performance.now();
    this.update({ acceptedMs: null, soundMs: null, furthestMs: 0, starting: true, errors: [] });
    this.expect(startTimeoutMs, "Spotify accepted the song, but it never started moving.");

    try {
      await Promise.all([this.player.activateElement(), playTrack(this.deviceId, track)]);
      this.update({ acceptedMs: performance.now() - this.startedAt });
    } catch (error) {
      this.fail(errorMessage(error));
    }
  }

  async togglePlay(): Promise<void> {
    try {
      await this.player?.togglePlay();
    } catch (error) {
      this.fail(errorMessage(error));
    }
  }

  private async checkDrm(): Promise<void> {
    this.update({ drm: await detectDrm() });
  }

  private openPlayer(): void {
    const player = new Spotify.Player({
      name: "spot",
      volume: 0.5,
      getOAuthToken: (reply) => {
        void this.sendToken(reply);
      },
    });

    player.addListener("ready", ({ device_id: deviceId }) => {
      clearTimeout(this.deadline);
      this.deviceId = deviceId;
      this.update({ readyMs: this.snapshot.readyMs ?? performance.now() - this.connectedAt });
    });

    player.addListener("not_ready", () => {
      this.fail("The player went offline.");
    });

    player.addListener("autoplay_failed", () => {
      this.fail("autoplay_failed: the app wasn’t allowed to start sound without a click.");
    });

    for (const name of sdkErrors) {
      player.addListener(name, ({ message }) => {
        this.fail(`${name}: ${message}`);
      });
    }

    this.player = player;
    this.expect(readyTimeoutMs, "Spotify’s player loaded, but never became ready.");
    void this.start(player);
  }

  private async start(player: Spotify.Player): Promise<void> {
    const connected = await player.connect();

    if (this.player !== player) {
      return;
    }

    if (!connected) {
      this.fail("Spotify’s player couldn’t connect.");

      return;
    }

    this.poll = setInterval(() => {
      void this.readPosition(player);
    }, pollMs);
  }

  private async sendToken(reply: (token: string) => void): Promise<void> {
    try {
      reply(await getAccessToken());
    } catch (error) {
      this.fail(errorMessage(error));
    }
  }

  private async readPosition(player: Spotify.Player): Promise<void> {
    const state = await player.getCurrentState();

    if (state === null || this.player !== player) {
      return;
    }

    const song = toSong(state);
    const elapsedMs = performance.now() - this.startedAt;
    const moving =
      this.snapshot.starting &&
      this.snapshot.acceptedMs !== null &&
      !song.paused &&
      song.positionMs > 0 &&
      song.positionMs <= elapsedMs;
    const started = moving || this.snapshot.soundMs !== null;

    if (moving) {
      clearTimeout(this.deadline);
    }

    this.update({
      song,
      furthestMs: started ? Math.max(this.snapshot.furthestMs, song.positionMs) : 0,
      ...(moving ? { starting: false, soundMs: elapsedMs } : {}),
    });
  }

  private expect(ms: number, message: string): void {
    clearTimeout(this.deadline);
    this.deadline = setTimeout(() => {
      this.fail(message);
    }, ms);
  }

  private fail(message: string): void {
    clearTimeout(this.deadline);
    this.update({ starting: false, errors: [...this.snapshot.errors, message] });
  }

  private update(change: Partial<PlaybackSnapshot>): void {
    if (this.closed) {
      return;
    }

    this.snapshot = { ...this.snapshot, ...change };

    for (const listener of this.listeners) {
      listener();
    }
  }
}
