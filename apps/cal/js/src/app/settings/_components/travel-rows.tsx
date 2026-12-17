import { toast } from "sonner";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { SelectField } from "@forthepeople/ui/components/select-field";
import { SelectItem } from "@forthepeople/ui/components/ui/select";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { HomeAddressRow } from "@/app/settings/_components/home-address-row";
import { useTravelSettings, useUpdateTravelSettings } from "@/lib/queries/travel";
import { travelModeLabels } from "@/lib/travel-format";
import type { PatchTravelSettingsBody, TravelSettings } from "@/lib/types/api";

const leaveValues = [
  { value: "-1", label: "Off" },
  { value: "0", label: "When it’s time to leave" },
  { value: "5", label: "5 minutes before" },
  { value: "10", label: "10 minutes before" },
  { value: "15", label: "15 minutes before" },
  { value: "20", label: "20 minutes before" },
  { value: "30", label: "30 minutes before" },
] as const;

type LeaveInt = NonNullable<PatchTravelSettingsBody["leaveMinutes"]>;

type DefaultMode = TravelSettings["travelMode"];

const defaultModes: DefaultMode[] = ["subway", "transit", "drive", "walk", "bike"];

function parseLeave(value: string): LeaveInt {
  const num = Number(value);

  if (num === 0 || num === 5 || num === 10 || num === 15 || num === 20 || num === 30) {
    return num;
  }

  return -1;
}

function useSaveTravel() {
  const update = useUpdateTravelSettings();

  return (body: PatchTravelSettingsBody) => {
    update.mutate(
      { body },
      {
        onError: (error) => {
          toast.error("Couldn’t update leave alerts", { description: errorMessage(error) });
        },
      },
    );
  };
}

export function TravelSection() {
  const settings = useTravelSettings();
  const save = useSaveTravel();

  if (settings.data?.enabled !== true) {
    return null;
  }

  const { leaveMinutes, travelMode, homeAddress } = settings.data;

  return (
    <ListSection
      header="Leave alerts"
      footer="Travel times come from Google Maps. Change how you get to one event from the event itself."
    >
      <ListRow className="py-3">
        <div className="w-full">
          <SelectField
            label="Alert me"
            name="leaveMinutes"
            defaultValue={leaveMinutes === null ? "-1" : String(leaveMinutes)}
            onValueChange={(next) => {
              save({ leaveMinutes: parseLeave(next) });
            }}
          >
            {leaveValues.map((option) => (
              <SelectItem key={option.value} value={option.value}>
                {option.label}
              </SelectItem>
            ))}
          </SelectField>
        </div>
      </ListRow>
      <ListRow className="py-3">
        <div className="w-full">
          <SelectField
            label="Usually get there by"
            name="travelMode"
            defaultValue={travelMode}
            onValueChange={(next) => {
              const mode = defaultModes.find((item) => item === next);

              if (mode !== undefined) {
                save({ travelMode: mode });
              }
            }}
          >
            {defaultModes.map((mode) => (
              <SelectItem key={mode} value={mode}>
                {travelModeLabels[mode]}
              </SelectItem>
            ))}
          </SelectField>
        </div>
      </ListRow>
      <HomeAddressRow address={homeAddress} />
    </ListSection>
  );
}
