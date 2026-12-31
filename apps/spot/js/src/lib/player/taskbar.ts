import type { SpotPlayer } from "@/lib/player/player";
import type { PlayerSnapshot } from "@/lib/player/state";

const playbackPath = "/api/desktop/playback";
const pressEvent = "spot:taskbar";
const nothingPlaying = JSON.stringify({ playing: false, canToggle: false, canSkip: false });

declare global {
  interface Window {
    chrome?: { webview?: { postMessage: (message: string) => void } };
  }
}

function describe({ track, paused, device }: PlayerSnapshot): string {
  return JSON.stringify({
    playing: track !== null && !paused,
    canToggle: track !== null,
    canSkip: track !== null && device !== null,
  });
}

function press(player: SpotPlayer, action: unknown): void {
  if (action === "toggle") {
    void player.toggle();
  } else if (action === "next" || action === "previous") {
    void player.skip(action);
  }
}

export function connectTaskbar(player: SpotPlayer): () => void {
  let wanted = nothingPlaying;
  let shown: string | null = null;
  let sending = false;

  const send = async () => {
    if (sending || wanted === shown) {
      return;
    }

    const body = wanted;

    sending = true;
    await fetch(playbackPath, { method: "PUT", body }).catch(() => null);
    sending = false;
    shown = body;
    await send();
  };

  const show = (playback: string) => {
    wanted = playback;
    void send();
  };

  const onPress = (event: Event) => {
    press(player, event instanceof CustomEvent ? event.detail : null);
  };

  const unsubscribe = player.subscribe(() => {
    show(describe(player.getSnapshot()));
  });

  show(describe(player.getSnapshot()));
  globalThis.addEventListener(pressEvent, onPress);
  globalThis.window.chrome?.webview?.postMessage("wails:runtime:ready");

  return () => {
    unsubscribe();
    globalThis.removeEventListener(pressEvent, onPress);
    show(nothingPlaying);
  };
}
