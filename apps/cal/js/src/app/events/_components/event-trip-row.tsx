import { toast } from "sonner";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { TripIcon, TripSkeleton, TripText } from "@/app/events/_components/event-trip-text";
import { TripModePicker } from "@/app/events/_components/trip-mode-picker";
import { EventDetailRow } from "@/components/event-card/event-detail-rows";
import { HomeAddressField } from "@/components/home-address-field";
import { useSetTripMode } from "@/lib/queries/travel";
import { isOnlineEvent } from "@/lib/travel-format";
import type { TravelMode, TravelSettings, Trip, TripModeChoice } from "@/lib/types/api";
import type { Event } from "@/lib/types/calendar";

interface EventTripRowProps {
  event: Event;
  trip: Trip | undefined;
  settings: TravelSettings;
  alerts: boolean;
  now: Date;
}

function modeChoice(chosen: TravelMode, usual: TravelMode, online: boolean): TripModeChoice {
  return chosen === (online ? "off" : usual) ? "default" : chosen;
}

export function EventTripRow({ event, trip, settings, alerts, now }: EventTripRowProps) {
  const online = isOnlineEvent(event);
  const setMode = useSetTripMode(event.id, online);
  const usual = settings.travelMode;
  const mode = trip?.mode ?? (online ? "off" : usual);
  const routing = setMode.isPending && mode !== "off" && settings.homeAddress !== "";

  if (trip?.status === "unavailable" || trip?.status === "not-routable") {
    return null;
  }

  return (
    <EventDetailRow icon={<TripIcon mode={mode} />}>
      <div className="flex min-h-10 flex-col">
        {trip === undefined || routing ? (
          <TripSkeleton />
        ) : (
          <TripText trip={trip} alertMinutes={alerts ? settings.leaveMinutes : null} now={now} />
        )}
      </div>
      {trip?.status === "needs-home" ? (
        <HomeAddressField settings={settings} className="mt-2.5 rounded-xl bg-fill px-3 py-2" />
      ) : null}
      <TripModePicker
        mode={mode}
        onChange={(chosen) => {
          setMode.mutate(
            {
              params: { path: { eventId: event.id } },
              body: { mode: modeChoice(chosen, usual, online) },
            },
            {
              onError: (error) => {
                toast.error("Couldn’t change how you’re getting there", {
                  description: errorMessage(error),
                });
              },
            },
          );
        }}
      />
    </EventDetailRow>
  );
}
