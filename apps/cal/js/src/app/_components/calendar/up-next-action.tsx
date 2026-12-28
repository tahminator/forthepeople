import { NavigationIcon, VideoIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";

import { safeHttpUrl } from "@/components/event-card/event-format";
import { MapsButton } from "@/components/maps-button";
import { directionsHref } from "@/lib/maps";
import { useTravelSettings } from "@/lib/queries/travel";
import { directionsMode, isPhysicalPlace } from "@/lib/travel-format";
import type { Trip } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

const actionClass =
  "relative z-1 shrink-0 rounded-full bg-event text-event-foreground hover:opacity-90";

export function UpNextAction({ event, trip }: { event: Event; trip: Trip | undefined }) {
  const settings = useTravelSettings();
  const conference = safeHttpUrl(event.conferenceUrl);

  if (conference !== null) {
    return (
      <Button asChild size="sm" className={actionClass}>
        <a href={conference.href} target="_blank" rel="noopener noreferrer">
          <VideoIcon aria-hidden="true" />
          Join
        </a>
      </Button>
    );
  }

  return isPhysicalPlace(event.location) ? (
    <MapsButton
      size="icon"
      aria-label="Directions"
      className={actionClass}
      href={(app) =>
        directionsHref(app, {
          origin: settings.data?.homeAddress ?? "",
          destination: event.location.trim(),
          mode: directionsMode(trip?.mode, settings.data?.travelMode ?? "subway"),
        })
      }
    >
      <NavigationIcon aria-hidden="true" />
    </MapsButton>
  ) : null;
}
