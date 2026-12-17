import { ListLinkRow } from "@forthepeople/ui/components/list-section";

import { accountKind } from "@/app/connections/_components/account-labels";
import { accountPath } from "@/app/connections/_components/account-links";
import { AccountLogo } from "@/components/account-logo";
import { formatMoney } from "@/lib/format";
import type { Account } from "@/lib/types/api";

function accountLink(account: Account): string {
  return account.type === "investment"
    ? `/investments/accounts/${account.id}`
    : accountPath(account.id);
}

export function ConnectionAccountRow({ account }: { account: Account }) {
  return (
    <ListLinkRow
      to={accountLink(account)}
      state={{ title: account.displayName }}
      preventScrollReset
      leading={
        <span className="flex w-10 items-center justify-center">
          <AccountLogo account={account} />
        </span>
      }
      title={
        <>
          {account.displayName}
          {account.mask === null ? null : (
            <span className="text-muted-foreground"> ••{account.mask}</span>
          )}
        </>
      }
      subtitle={accountKind(account)}
      trailing={
        <p className="shrink-0 type-body tabular-nums">
          {account.currentBalance === null
            ? "—"
            : formatMoney(account.currentBalance, account.currency)}
        </p>
      }
      chevron
    />
  );
}
