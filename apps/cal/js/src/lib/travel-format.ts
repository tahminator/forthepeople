import { safeHttpUrl } from "@/components/event-card/event-format";
import type { TravelMode } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

export const travelModes: TravelMode[] = ["subway", "transit", "drive", "walk", "bike", "off"];

export const travelModeLabels: Record<TravelMode, string> = {
  subway: "Subway",
  transit: "Bus & subway",
  drive: "Drive",
  walk: "Walk",
  bike: "Bike",
  off: "Off",
};

const travelModePhrases: Record<TravelMode, string> = {
  subway: "by subway",
  transit: "by transit",
  drive: "driving",
  walk: "walking",
  bike: "by bike",
  off: "",
};

export function travelModePhrase(mode: TravelMode): string {
  return travelModePhrases[mode];
}

export function formatTravelDuration(seconds: number): string {
  const minutes = Math.max(1, Math.ceil(seconds / 60));

  if (minutes < 60) {
    return `${minutes} min`;
  }

  const hours = Math.floor(minutes / 60);
  const rest = minutes % 60;

  return rest === 0 ? `${hours} hr` : `${hours} hr ${rest} min`;
}

export type TripPlan = "hidden" | "needs-location" | "plan";

export function tripPlan(event: Event, now: Date): TripPlan {
  const location = event.location.trim();

  if (
    event.id === "" ||
    event.allDay ||
    event.status === "cancelled" ||
    Date.parse(event.start) <= now.getTime() ||
    safeHttpUrl(location) !== null
  ) {
    return "hidden";
  }

  return location === "" ? "needs-location" : "plan";
}

export function isOnlineEvent(event: Event): boolean {
  return event.conferenceUrl.trim() !== "" || safeHttpUrl(event.location.trim()) !== null;
}

const mapsTravelModes: Record<TravelMode, string> = {
  subway: "transit",
  transit: "transit",
  drive: "driving",
  walk: "walking",
  bike: "bicycling",
  off: "transit",
};

export function directionsHref(origin: string, destination: string, mode: TravelMode): string {
  const params = new URLSearchParams({
    api: "1",
    origin,
    destination,
    travelmode: mapsTravelModes[mode],
  });

  return `https://www.google.com/maps/dir/?${params.toString()}`;
}
