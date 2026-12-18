import { useSettingsItems } from "@forthepeople/platform/components/settings/settings-items";
import { SettingsLayout } from "@forthepeople/platform/components/settings/settings-layout";

import {
  CalendarAccountsSection,
  calendarAccountsTerms,
} from "@/app/settings/_components/calendar-accounts-section";
import {
  PlacesSettingsRow,
  placesSettingsTerms,
} from "@/app/settings/_components/places-settings-row";
import { useAccounts } from "@/lib/queries/accounts";

export function SettingsPage() {
  const settings = useSettingsItems();
  const accounts = useAccounts();
  const accountTerms = (accounts.data?.items ?? []).flatMap((account) => [
    account.email,
    account.displayName ?? "",
  ]);

  return (
    <SettingsLayout
      homeLabel="Schedule"
      suggestion="Try notifications, places, theme, storage, or account."
      groups={[
        {
          key: "calendar-accounts",
          terms: [...calendarAccountsTerms, ...accountTerms],
          section: <CalendarAccountsSection />,
        },
        settings.preferences([
          settings.notifications,
          { key: "places", terms: placesSettingsTerms, row: <PlacesSettingsRow /> },
          settings.appearance,
          settings.storage,
        ]),
        settings.workspace([settings.mcp, settings.admin]),
        settings.account,
      ]}
    />
  );
}
