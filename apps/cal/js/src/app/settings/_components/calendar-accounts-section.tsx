import { CalendarIcon, PlusIcon } from "lucide-react";

import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";
import { ListSection } from "@forthepeople/ui/components/list-section";

import { accountColorClass } from "@/lib/account-colors";
import { useAccounts } from "@/lib/queries/accounts";
import type { Account } from "@/lib/types/api";

export const calendarAccountsTerms = [
  "google",
  "accounts",
  "calendars",
  "sync",
  "reconnect",
  "add account",
] as const;

function accountValue(account: Account): string | undefined {
  if (account.status === "needs_reauth") {
    return "Reconnect";
  }

  return account.isDefault ? "Default" : undefined;
}

export function CalendarAccountsSection() {
  const accounts = useAccounts();
  const items = accounts.data?.items ?? [];
  const limit = accounts.data?.limit ?? 10;

  return (
    <ListSection header="Google accounts">
      {items.map((account) => (
        <SettingsLinkRow
          key={account.id}
          to={`/settings/accounts/${account.id}`}
          icon={
            <span
              aria-hidden="true"
              className={`size-3 rounded-full ${accountColorClass[account.color]}`}
            />
          }
          iconClassName="bg-muted"
          title={account.displayName ?? account.email}
          subtitle={account.displayName === null ? undefined : account.email}
          value={accountValue(account)}
        />
      ))}
      {items.length < limit ? (
        <SettingsLinkRow
          to="/settings/accounts/new"
          icon={items.length === 0 ? <CalendarIcon /> : <PlusIcon />}
          iconClassName="bg-primary/15 text-primary"
          title="Add Google account"
          subtitle="Personal Gmail or Google Workspace"
        />
      ) : null}
    </ListSection>
  );
}
