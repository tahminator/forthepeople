import { CalendarIcon } from "lucide-react";

import type { SettingsItem } from "@forthepeople/platform/components/settings/settings-layout";
import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";

import { useCalStatus } from "@/lib/queries/cal";

const calTerms = ["cal", "calendar", "embed", "invite", "invites", "rsvp"];

export function useCalSettingsItem(): SettingsItem {
  const cal = useCalStatus();

  return {
    key: "cal",
    terms: calTerms,
    available: cal.data?.available === true,
    row: (
      <SettingsLinkRow
        to="/settings/cal"
        icon={<CalendarIcon />}
        iconClassName="bg-primary/15 text-primary"
        title="cal"
        subtitle="Live calendar cards and RSVP"
        value={cal.data?.connected === true ? "Connected" : "Off"}
      />
    ),
  };
}
