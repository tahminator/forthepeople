import { MapPinIcon } from "lucide-react";

import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";

import { useTravelSettings } from "@/lib/queries/travel";

export const placesSettingsTerms = [
  "places",
  "home",
  "address",
  "travel",
  "leave",
  "directions",
  "commute",
  "maps",
  "apple maps",
  "google maps",
  "subway",
  "drive",
];

function placesValue(address: string | undefined): string | undefined {
  if (address === undefined) {
    return undefined;
  }

  return address === "" ? "No home set" : address;
}

export function PlacesSettingsRow() {
  const settings = useTravelSettings();

  return (
    <SettingsLinkRow
      to="/settings/places"
      icon={<MapPinIcon />}
      iconClassName="bg-success/15 text-success"
      title="Places"
      value={placesValue(settings.data?.homeAddress)}
    />
  );
}
