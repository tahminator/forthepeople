import { MapPinPlusIcon, NavigationIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { TripIcon, TripSkeleton, TripText } from "@/app/events/_components/event-trip-text";
import { TripModeSelect } from "@/app/events/_components/trip-mode-select";
import { EventDetailRow } from "@/components/event-card/event-detail-rows";
import { useTravelSettings, useTrip } from "@/lib/queries/travel";
import { directionsHref, isOnlineEvent, tripPlan } from "@/lib/travel-format";
import type { TravelMode } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

const directionStatuses = new Set(["ready", "no-route", "pending"]);

function NeedsLocationRow() {
  return (
    <EventDetailRow icon={<MapPinPlusIcon aria-hidden="true" />}>
      <span className="type-footnote text-muted-foreground">
        Add a location to see when to leave
      </span>
    </EventDetailRow>
  );
}

function DirectionsButton({
  home,
  location,
  mode,
}: {
  home: string;
  location: string;
  mode: TravelMode;
}) {
  if (home === "") {
    return null;
  }

  return (
    <Button asChild size="sm" variant="secondary" className="mt-2 rounded-full">
      <a href={directionsHref(home, location, mode)} target="_blank" rel="noopener noreferrer">
        <NavigationIcon aria-hidden="true" />
        Directions
      </a>
    </Button>
  );
}

export function EventTripRow({ event }: { event: Event }) {
  const now = useNow();
  const plan = tripPlan(event, new Date(now));
  const trip = useTrip(event.id, plan === "plan");
  const settings = useTravelSettings();

  if (plan === "hidden" || trip.isError || settings.data?.enabled === false) {
    return null;
  }

  if (plan === "needs-location") {
    return <NeedsLocationRow />;
  }

  const { data } = trip;

  if (data !== undefined && (data.status === "unavailable" || data.status === "not-routable")) {
    return null;
  }

  const online = isOnlineEvent(event);
  const fallback = settings.data?.travelMode ?? "subway";
  const mode = data?.mode ?? (online ? "off" : fallback);

  return (
    <EventDetailRow icon={<TripIcon mode={mode} />}>
      <div className="flex items-start gap-3">
        <div className="flex min-w-0 flex-1 flex-col items-start">
          {data === undefined ? <TripSkeleton /> : <TripText trip={data} />}
          {data !== undefined && directionStatuses.has(data.status) ? (
            <DirectionsButton
              home={settings.data?.homeAddress ?? ""}
              location={event.location}
              mode={mode}
            />
          ) : null}
        </div>
        <TripModeSelect eventId={event.id} mode={mode} fallback={fallback} online={online} />
      </div>
    </EventDetailRow>
  );
}
