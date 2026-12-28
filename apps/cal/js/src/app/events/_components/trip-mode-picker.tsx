import { cn } from "@forthepeople/ui/lib/utils";

import { TripIcon } from "@/app/events/_components/event-trip-text";
import { travelModeLabels, travelModes } from "@/lib/travel-format";
import type { TravelMode } from "@/lib/types/api";

export function TripModePicker({
  mode,
  onChange,
}: {
  mode: TravelMode;
  onChange: (mode: TravelMode) => void;
}) {
  return (
    <fieldset className="mt-2.5 grid grid-cols-6 gap-0.5 rounded-full border-0 bg-fill p-1">
      <legend className="sr-only">Get there by</legend>
      {travelModes.map((item) => {
        const selected = item === mode;

        return (
          <button
            key={item}
            type="button"
            aria-pressed={selected}
            aria-label={item === "off" ? "Don’t plan a trip" : travelModeLabels[item]}
            title={travelModeLabels[item]}
            onClick={() => {
              if (!selected) {
                onChange(item);
              }
            }}
            className={cn(
              "relative flex h-9 items-center justify-center rounded-full transition-colors outline-none after:absolute after:inset-x-0 after:-inset-y-1 focus-visible:ring-4 focus-visible:ring-ring/35 [&_svg]:size-5",
              selected
                ? "bg-card text-foreground shadow-xs"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            <TripIcon mode={item} />
          </button>
        );
      })}
    </fieldset>
  );
}
