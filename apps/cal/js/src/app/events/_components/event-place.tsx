import { MapPinIcon, MapPinPlusIcon } from "lucide-react";

import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { EventTripRow } from "@/app/events/_components/event-trip-row";
import { PlaceRow } from "@/app/events/_components/place-row";
import { EventDetailRow } from "@/components/event-card/event-detail-rows";
import { safeHttpUrl } from "@/components/event-card/event-format";
import { useTravelSettings, useTrip } from "@/lib/queries/travel";
import { directionsMode, isOnlineEvent, isPhysicalPlace, tripPlan } from "@/lib/travel-format";
import type { Event } from "@/lib/types/calendar";

interface EventPlaceProps {
  event: Event;
  alerts: boolean;
  onAddLocation: (() => void) | undefined;
}

function LinkRow({ url, label }: { url: URL; label: string }) {
  return (
    <EventDetailRow icon={<MapPinIcon aria-hidden="true" />}>
      <a
        href={url.href}
        target="_blank"
        rel="noopener noreferrer"
        className="type-body break-words text-primary"
      >
        {label}
      </a>
    </EventDetailRow>
  );
}

function AddLocationRow({ onAddLocation }: { onAddLocation: () => void }) {
  return (
    <EventDetailRow icon={<MapPinPlusIcon aria-hidden="true" />}>
      <button
        type="button"
        className="-my-2 flex w-full flex-col rounded-xl py-2 text-left outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-70"
        onClick={onAddLocation}
      >
        <span className="type-body text-primary">Add location</span>
        <span className="type-footnote text-muted-foreground">See when to leave</span>
      </button>
    </EventDetailRow>
  );
}

export function EventPlace({ event, alerts, onAddLocation }: EventPlaceProps) {
  const now = new Date(useNow());
  const plan = tripPlan(event, now);
  const settings = useTravelSettings();
  const trip = useTrip(event.id, plan === "plan");
  const url = safeHttpUrl(event.location);

  if (url !== null) {
    return url.href === safeHttpUrl(event.conferenceUrl)?.href ? null : (
      <LinkRow url={url} label={event.location} />
    );
  }

  if (!isPhysicalPlace(event.location)) {
    return plan === "needs-location" &&
      onAddLocation !== undefined &&
      settings.data?.enabled === true ? (
      <AddLocationRow onAddLocation={onAddLocation} />
    ) : null;
  }

  return (
    <>
      <PlaceRow
        location={event.location.trim()}
        home={settings.data?.homeAddress ?? ""}
        mode={directionsMode(trip.data?.mode, settings.data?.travelMode ?? "subway")}
        withDirections={!isOnlineEvent(event) || (trip.data?.mode ?? "off") !== "off"}
      />
      {plan === "plan" && !trip.isError && settings.data?.enabled === true ? (
        <EventTripRow
          event={event}
          trip={trip.data}
          settings={settings.data}
          alerts={alerts}
          now={now}
        />
      ) : null}
    </>
  );
}
