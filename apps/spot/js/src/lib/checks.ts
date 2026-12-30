import type { PlaybackSnapshot } from "@/lib/playback-test";

const previewMs = 30_000;

export interface Check {
  title: string;
  status: "failed" | "passed" | "pending" | "unknown";
  value: string;
}

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(1)} s`;
}

export function formatPosition(ms: number): string {
  const total = Math.floor(ms / 1000);

  return `${String(Math.floor(total / 60))}:${String(total % 60).padStart(2, "0")}`;
}

function timed(title: string, ms: number | null, failed: boolean): Check {
  if (ms !== null) {
    return { title, status: "passed", value: seconds(ms) };
  }

  return failed
    ? { title, status: "failed", value: "Failed" }
    : { title, status: "pending", value: "" };
}

function drmCheck(drm: string | null | undefined): Check {
  const title = "Copy protection";

  if (drm === undefined) {
    return { title, status: "pending", value: "" };
  }

  return drm === null
    ? { title, status: "unknown", value: "Not visible here" }
    : { title, status: "passed", value: drm };
}

export function toChecks(snapshot: PlaybackSnapshot): Check[] {
  const { drm, sdkMs, readyMs, acceptedMs, soundMs, furthestMs, errors } = snapshot;
  const failed = errors.length > 0;

  return [
    drmCheck(drm),
    timed("Spotify’s player loads", sdkMs, failed),
    timed("Mac is ready to play", readyMs, failed && sdkMs !== null),
    timed("Spotify accepts the song", acceptedMs, failed && readyMs !== null),
    timed("Song is moving", soundMs, failed && acceptedMs !== null),
    {
      title: "Plays past a 30-second preview",
      status: furthestMs > previewMs ? "passed" : "pending",
      value: furthestMs > 0 ? formatPosition(furthestMs) : "",
    },
  ];
}

export function toReport(snapshot: PlaybackSnapshot): string {
  return [
    "spot playback test",
    ...toChecks(snapshot).map(({ title, status, value }) => `${title}: ${status} ${value}`.trim()),
    ...snapshot.errors.map((error) => `Error: ${error}`),
    navigator.userAgent,
  ].join("\n");
}
