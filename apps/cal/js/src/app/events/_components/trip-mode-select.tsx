import { toast } from "sonner";

import { SelectItem } from "@forthepeople/ui/components/ui/select";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { InlineSelect } from "@/app/_components/event-form/inline-select";
import { useSetTripMode } from "@/lib/queries/travel";
import { travelModeLabels, travelModes } from "@/lib/travel-format";
import type { TravelMode, TripModeChoice } from "@/lib/types/api";

interface TripModeSelectProps {
  eventId: string;
  mode: TravelMode;
  fallback: TravelMode;
  online: boolean;
}

function modeChoice(chosen: TravelMode, fallback: TravelMode, online: boolean): TripModeChoice {
  if (online) {
    return chosen === "off" ? "default" : chosen;
  }

  return chosen === fallback ? "default" : chosen;
}

export function TripModeSelect({ eventId, mode, fallback, online }: TripModeSelectProps) {
  const setMode = useSetTripMode(eventId, online);

  return (
    <InlineSelect
      id="trip-mode"
      name="tripMode"
      value={mode}
      onValueChange={(next) => {
        const chosen = travelModes.find((item) => item === next) ?? fallback;

        setMode.mutate(
          {
            params: { path: { eventId } },
            body: { mode: modeChoice(chosen, fallback, online) },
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
  );
}
