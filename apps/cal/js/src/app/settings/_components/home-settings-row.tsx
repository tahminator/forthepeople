import { HouseIcon } from "lucide-react";

import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";

import { useTravelSettings } from "@/lib/queries/travel";

export const homeSettingsTerms = [
  "home",
  "address",
  "travel",
  "leave",
  "directions",
  "commute",
  "maps",
];

function homeValue(address: string | undefined): string | undefined {
  if (address === undefined) {
    return undefined;
  }

  return address === "" ? "Not set" : address;
}

export function HomeSettingsRow() {
  const settings = useTravelSettings();
  const address = settings.data?.homeAddress;

  return (
    <SettingsLinkRow
      to="/settings/home"
      icon={<HouseIcon />}
      iconClassName="bg-success/15 text-success"
      title="Home"
      value={homeValue(address)}
    />
  );
}
