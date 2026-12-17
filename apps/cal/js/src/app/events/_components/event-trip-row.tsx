import { toast } from "sonner";

import { SelectItem } from "@forthepeople/ui/components/ui/select";
import { errorMessage } from "@forthepeople/ui/lib/errors";
import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { InlineSelect } from "@/app/_components/event-form/inline-select";
import { TripIcon, TripSkeleton, TripText } from "@/app/events/_components/event-trip-text";
import { EventDetailRow } from "@/components/event-card/event-details";
import { useSetTripMode, useTravelSettings, useTrip } from "@/lib/queries/travel";
import { canPlanTrip, travelModeLabels, travelModes } from "@/lib/travel-format";
import type { Event } from "@/lib/types/calendar";

export function EventTripRow({ event }: { event: Event }) {
  const now = useNow();
  const enabled = canPlanTrip(event, new Date(now));
  const trip = useTrip(event.id, enabled);
  const settings = useTravelSettings();
  const setMode = useSetTripMode(event.id);

  if (!enabled || trip.isError) {
    return null;
  }

  const { data } = trip;

  if (data !== undefined && (data.status === "unavailable" || data.status === "not-routable")) {
    return null;
  }

  const mode = data?.mode ?? settings.data?.travelMode ?? "subway";
  const fallback = settings.data?.travelMode ?? "subway";

  return (
    <EventDetailRow icon={<TripIcon mode={mode} />}>
      <div className="flex items-start gap-3">
        <div className="flex min-w-0 flex-1 flex-col">
          {data === undefined ? <TripSkeleton /> : <TripText trip={data} />}
        </div>
        <InlineSelect
          id="trip-mode"
          name="tripMode"
          value={mode}
          onValueChange={(next) => {
            const chosen = travelModes.find((item) => item === next) ?? fallback;

            setMode.mutate(
              {
                params: { path: { eventId: event.id } },
                body: { mode: chosen === fallback ? "default" : chosen },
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
        >
          {travelModes.map((item) => (
            <SelectItem key={item} value={item}>
              {travelModeLabels[item]}
            </SelectItem>
          ))}
        </InlineSelect>
      </div>
    </EventDetailRow>
  );
}
