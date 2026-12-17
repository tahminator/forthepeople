import { KeyRoundIcon } from "lucide-react";

import { useSettingsItems } from "@forthepeople/platform/components/settings/settings-items";
import { SettingsLayout } from "@forthepeople/platform/components/settings/settings-layout";
import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";

const providerKeyTerms = [
  "provider",
  "keys",
  "plaid",
  "alpaca",
  "api",
  "integrations",
  "bank",
  "brokerage",
  "prices",
];

export function SettingsPage() {
  const settings = useSettingsItems();

  return (
    <SettingsLayout
      homeLabel="Home"
      suggestion="Try provider keys, notifications, theme, or account."
      groups={[
        {
          key: "integrations",
          header: "Integrations",
          items: [
            {
              key: "provider-keys",
              terms: providerKeyTerms,
              row: (
                <SettingsLinkRow
                  to="/settings/keys"
                  icon={<KeyRoundIcon />}
                  title="Provider keys"
                  subtitle="Plaid and Alpaca"
                />
              ),
            },
          ],
        },
        settings.preferences([settings.notifications, settings.appearance]),
        settings.workspace([settings.mcp, settings.admin]),
        settings.account,
      ]}
    />
  );
}
