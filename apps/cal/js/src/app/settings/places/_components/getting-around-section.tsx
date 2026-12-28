import { toast } from "sonner";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { SelectItem } from "@forthepeople/ui/components/ui/select";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { InlineSelect } from "@/components/inline-select";
import { useMapsApp } from "@/lib/hooks/use-maps-app";
import { mapsAppLabels, mapsApps, saveMapsApp } from "@/lib/maps";
import { useUpdateTravelSettings } from "@/lib/queries/travel";
import { travelModeLabels } from "@/lib/travel-format";
import type { TravelSettings } from "@/lib/types/api";

const usualModes: TravelSettings["travelMode"][] = ["subway", "transit", "drive", "walk", "bike"];

function UsualModeRow({ travelMode }: { travelMode: TravelSettings["travelMode"] }) {
  const update = useUpdateTravelSettings();

  return (
    <ListRow className="not-first:before:left-4">
      <ListRowLabel title="Get there by" />
      <InlineSelect
        id="travel-mode"
        name="travelMode"
        label="Get there by"
        value={travelMode}
        onValueChange={(next) => {
          const mode = usualModes.find((item) => item === next);

          if (mode !== undefined) {
            update.mutate(
              { body: { travelMode: mode } },
              {
                onError: (error) => {
                  toast.error("Couldn’t update how you get around", {
                    description: errorMessage(error),
                  });
                },
              },
            );
          }
        }}
      >
        {usualModes.map((mode) => (
          <SelectItem key={mode} value={mode}>
            {travelModeLabels[mode]}
          </SelectItem>
        ))}
      </InlineSelect>
    </ListRow>
  );
}

function MapsAppRow() {
  const app = useMapsApp();

  return (
    <ListRow className="not-first:before:left-4">
      <ListRowLabel title="Open places in" />
      <InlineSelect
        id="maps-app"
        name="mapsApp"
        label="Open places in"
        value={app ?? "ask"}
        onValueChange={(next) => {
          saveMapsApp(mapsApps.find((item) => item === next) ?? null);
        }}
      >
        <SelectItem value="ask">Ask me</SelectItem>
        {mapsApps.map((item) => (
          <SelectItem key={item} value={item}>
            {mapsAppLabels[item]}
          </SelectItem>
        ))}
      </InlineSelect>
    </ListRow>
  );
}

export function GettingAroundSection({ settings }: { settings: TravelSettings }) {
  const pickMaps = mapsApps.length > 1;

  if (!settings.enabled && !pickMaps) {
    return null;
  }

  return (
    <ListSection
      header="Getting around"
      {...(pickMaps ? { footer: "The maps app is saved on this device only." } : {})}
    >
      {settings.enabled ? <UsualModeRow travelMode={settings.travelMode} /> : null}
      {pickMaps ? <MapsAppRow /> : null}
    </ListSection>
  );
}
