import { thisDeviceName } from "@/lib/player/this-device";
import { getAccessToken } from "@/lib/spotify/token";

const sdkUrl = "https://sdk.scdn.co/spotify-player.js";
const sdkFrameUrl = "https://sdk.scdn.co/embedded/index.html";
const ownFrameUrl = "/spotify-player.html";
const volumeKey = "spot-volume";
const defaultVolume = 0.7;

const fatalErrors: [Spotify.ErrorTypes, string][] = [
  ["initialization_error", "This browser can’t play Spotify. Pick another device to play on."],
  ["authentication_error", "Spotify didn’t accept the sign-in. Connect it again in Settings."],
  ["account_error", "Playing music here needs Spotify Premium."],
];

export interface LocalPlayerEvents {
  onReady: (deviceId: string) => void;
  onOffline: () => void;
  onState: (state: Spotify.PlaybackState | null) => void;
  onFatal: (message: string) => void;
  onError: (message: string) => void;
}

function swapSdkFrame(): void {
  document
    .querySelector<HTMLIFrameElement>(`iframe[src="${sdkFrameUrl}"]`)
    ?.setAttribute("src", ownFrameUrl);
}

function loadSdk(onReady: () => void, onError: () => void): void {
  if ("Spotify" in globalThis) {
    onReady();

    return;
  }

  globalThis.window.onSpotifyWebPlaybackSDKReady = onReady;

  if (document.querySelector(`script[src="${sdkUrl}"]`) !== null) {
    return;
  }

  const script = document.createElement("script");

  script.src = sdkUrl;
  script.addEventListener("load", swapSdkFrame);
  script.addEventListener("error", () => {
    script.remove();
    onError();
  });
  document.head.append(script);
}

export function savedVolume(): number {
  const volume = Number(localStorage.getItem(volumeKey) ?? defaultVolume);

  return Number.isFinite(volume) && volume >= 0 && volume <= 1 ? volume : defaultVolume;
}

export class LocalPlayer {
  private player: Spotify.Player | null = null;
  private closed = false;
  private readonly events: LocalPlayerEvents;

  constructor(events: LocalPlayerEvents) {
    this.events = events;
  }

  open(): void {
    loadSdk(
      () => {
        void this.connect();
      },
      () => {
        this.events.onFatal("Couldn’t load Spotify’s player. Check your connection.");
      },
    );
  }

  close(): void {
    this.closed = true;
    this.player?.disconnect();
    this.player = null;
  }

  activate(): void {
    void this.player?.activateElement();
  }

  async toggle(): Promise<void> {
    await this.player?.togglePlay();
  }

  async seek(positionMs: number): Promise<void> {
    await this.player?.seek(positionMs);
  }

  async skip(direction: "next" | "previous"): Promise<void> {
    await (direction === "next" ? this.player?.nextTrack() : this.player?.previousTrack());
  }

  async setVolume(volume: number): Promise<void> {
    localStorage.setItem(volumeKey, String(volume));
    await this.player?.setVolume(volume);
  }

  private async connect(): Promise<void> {
    const deviceName = await thisDeviceName();

    if (this.closed || this.player !== null) {
      return;
    }

    const player = new Spotify.Player({
      name: deviceName,
      volume: savedVolume(),
      enableMediaSession: true,
      getOAuthToken: (reply) => {
        void this.sendToken(reply);
      },
    });

    player.addListener("ready", ({ device_id: deviceId }) => {
      this.events.onReady(deviceId);
    });
    player.addListener("not_ready", this.events.onOffline);
    player.addListener("player_state_changed", this.events.onState);
    player.addListener("autoplay_failed", () => {
      this.events.onError("Tap play to start the music.");
    });
    player.addListener("playback_error", () => {
      this.events.onError("Spotify couldn’t play this song here.");
    });

    for (const [name, message] of fatalErrors) {
      player.addListener(name, () => {
        this.events.onFatal(message);
      });
    }

    this.player = player;
    void player.connect();
  }

  private async sendToken(reply: (token: string) => void): Promise<void> {
    try {
      reply(await getAccessToken());
    } catch {
      this.events.onError("Couldn’t reach Spotify to keep playing.");
    }
  }
}
