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

export function canPlanTrip(event: Event, now: Date): boolean {
  const location = event.location.trim();

  return (
    event.id !== "" &&
    location !== "" &&
    safeHttpUrl(location) === null &&
    !event.allDay &&
    event.status !== "cancelled" &&
    Date.parse(event.start) > now.getTime()
  );
}
