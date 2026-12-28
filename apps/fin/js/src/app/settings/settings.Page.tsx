import { KeyRoundIcon, UsersIcon } from "lucide-react";

import { useSettingsItems } from "@forthepeople/platform/components/settings/settings-items";
import { SettingsLayout } from "@forthepeople/platform/components/settings/settings-layout";
import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";
import { useMe } from "@forthepeople/platform/lib/queries/me";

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

const userTerms = ["users", "connections", "plaid", "alpaca", "limit", "trial", "admin"];

export function SettingsPage() {
  const settings = useSettingsItems();
  const me = useMe();
  const users = {
    key: "users",
    terms: userTerms,
    available: me.data?.isAdmin === true,
    row: (
      <SettingsLinkRow
        to="/settings/admin"
        icon={<UsersIcon />}
        iconClassName="bg-chart-2/15 text-chart-2"
        title="Users"
      />
    ),
  };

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
                />
              ),
            },
          ],
        },
        settings.preferences([settings.notifications, settings.appearance]),
        settings.workspace([settings.mcp, users, settings.admin]),
        settings.account,
      ]}
    />
  );
}
