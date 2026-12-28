import { isPhysicalPlace } from "@/lib/travel-format";
import type { Event } from "@/lib/types/calendar";

const recentLimit = 40;

interface PlaceUse {
  place: string;
  events: Set<string>;
  latest: string;
}

export function recentPlaces(events: Iterable<Event>): string[] {
  const uses = new Map<string, PlaceUse>();

  for (const event of events) {
    const place = event.location.trim();

    if (isPhysicalPlace(place) && event.status !== "cancelled") {
      const key = place.toLowerCase();
      const use = uses.get(key) ?? { place, events: new Set<string>(), latest: "" };

      use.events.add(`${event.icalUid}-${event.start}`);

      if (event.start > use.latest) {
        use.latest = event.start;
        use.place = place;
      }

      uses.set(key, use);
    }
  }

  return [...uses.values()]
    .toSorted(
      (left, right) =>
        right.events.size - left.events.size || right.latest.localeCompare(left.latest),
    )
    .slice(0, recentLimit)
    .map((use) => use.place);
}
