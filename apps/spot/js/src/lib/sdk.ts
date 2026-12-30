const sdkUrl = "https://sdk.scdn.co/spotify-player.js";

interface SdkCallbacks {
  onReady: () => void;
  onError: () => void;
}

export function loadSdk({ onReady, onError }: SdkCallbacks): void {
  if ("Spotify" in globalThis) {
    onReady();

    return;
  }

  globalThis.window.onSpotifyWebPlaybackSDKReady = onReady;

  const script = document.createElement("script");

  script.src = sdkUrl;
  script.addEventListener("error", () => {
    script.remove();
    onError();
  });
  document.head.append(script);
}
