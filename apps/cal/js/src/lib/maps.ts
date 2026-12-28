import { detectPlatform } from "@forthepeople/platform/lib/pwa/platform";

import { openExternal } from "@/lib/event-share";
import type { TravelMode } from "@/lib/types/api";

export type MapsApp = "apple" | "google";

export interface MapsTrip {
  origin: string;
  destination: string;
  mode: TravelMode;
}

export const mapsAppLabels: Record<MapsApp, string> = {
  apple: "Apple Maps",
  google: "Google Maps",
};

const storageKey = "cal-maps-app";

const { userAgent, maxTouchPoints } = globalThis.navigator;
const onIos = detectPlatform(userAgent, maxTouchPoints).startsWith("ios");
const onApple = onIos || userAgent.includes("Macintosh");

export const mapsApps: readonly MapsApp[] = onApple ? ["apple", "google"] : ["google"];

const listeners = new Set<() => void>();

export function getMapsApp(): MapsApp | null {
  if (mapsApps.length === 1) {
    return mapsApps[0] ?? null;
  }

  const stored = globalThis.localStorage.getItem(storageKey);

  return mapsApps.find((app) => app === stored) ?? null;
}

export function saveMapsApp(app: MapsApp | null) {
  if (app === null) {
    globalThis.localStorage.removeItem(storageKey);
  } else {
    globalThis.localStorage.setItem(storageKey, app);
  }

  for (const listener of listeners) {
    listener();
  }
}

export function subscribeMapsApp(listener: () => void): () => void {
  listeners.add(listener);

  return () => {
    listeners.delete(listener);
  };
}

const googleModes: Record<TravelMode, string> = {
  subway: "transit",
  transit: "transit",
  drive: "driving",
  walk: "walking",
  bike: "bicycling",
  off: "transit",
};

const appleModes: Record<TravelMode, string | null> = {
  subway: "r",
  transit: "r",
  drive: "d",
  walk: "w",
  bike: null,
  off: "r",
};

function schemeHref(scheme: string, params: Record<string, string>): string {
  const query = Object.entries(params)
    .filter(([, value]) => value !== "")
    .map(([key, value]) => `${key}=${encodeURIComponent(value)}`)
    .join("&");

  return `${scheme}?${query}`;
}

export function placeHref(app: MapsApp, place: string): string {
  if (app === "apple") {
    return schemeHref("maps://", { q: place });
  }

  return onIos
    ? schemeHref("comgooglemaps://", { q: place })
    : schemeHref("https://www.google.com/maps/search/", { api: "1", query: place });
}

export function directionsHref(app: MapsApp, { origin, destination, mode }: MapsTrip): string {
  if (app === "apple") {
    return schemeHref("maps://", {
      saddr: origin,
      daddr: destination,
      dirflg: appleModes[mode] ?? "",
    });
  }

  return onIos
    ? schemeHref("comgooglemaps://", {
        saddr: origin,
        daddr: destination,
        directionsmode: googleModes[mode],
      })
    : schemeHref("https://www.google.com/maps/dir/", {
        api: "1",
        origin,
        destination,
        travelmode: googleModes[mode],
      });
}

export function openMaps(href: string) {
  if (href.startsWith("https:")) {
    openExternal(href);
  } else {
    globalThis.location.assign(href);
  }
}
