import { CalendarIcon, PlusIcon } from "lucide-react";

import { SettingsLinkRow } from "@/app/settings/_components/settings-link-row";
import type { SettingsMatchFn } from "@/app/settings/_hooks/use-settings-search";
import { calendarAccountsTerms } from "@/app/settings/_hooks/use-settings-search";
import { ListSection } from "@/components/list-section";
import { accountColorClass } from "@/lib/account-colors";
import { useAccounts } from "@/lib/queries/accounts";
import type { Account } from "@/lib/types/api";

function accountValue(account: Account): string | undefined {
  if (account.status === "needs_reauth") {
    return "Reconnect";
  }

  return account.isDefault ? "Default" : undefined;
}

export function CalendarAccountsSection({ matches }: { matches?: SettingsMatchFn }) {
  const accounts = useAccounts();
  const isMatch = matches ?? (() => true);
  const items = accounts.data?.items ?? [];
  const limit = accounts.data?.limit ?? 10;
  const shown = isMatch([
    ...calendarAccountsTerms,
    ...items.flatMap((acc) => [acc.email, acc.displayName ?? ""]),
  ]);

  if (!shown) {
    return null;
  }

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
