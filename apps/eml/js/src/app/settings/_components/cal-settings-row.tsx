import { CalendarIcon } from "lucide-react";

import { SettingsLinkRow } from "@/app/settings/_components/settings-link-row";
import type { SettingsMatchFn } from "@/app/settings/_hooks/use-settings-search";
import { calTerms } from "@/app/settings/_hooks/use-settings-search";
import { useCalStatus } from "@/lib/queries/cal";

export function CalSettingsRow({ matches }: { matches?: SettingsMatchFn }) {
  const cal = useCalStatus();
  const isMatch = matches ?? (() => true);

  if (cal.data?.available !== true || !isMatch(calTerms)) {
    return null;
  }

  return (
    <SettingsLinkRow
      to="/settings/cal"
      icon={<CalendarIcon />}
      iconClassName="bg-primary/15 text-primary"
      title="cal"
      subtitle="Live calendar cards and RSVP"
      value={cal.data.connected ? "Connected" : "Off"}
    />
  );
}
