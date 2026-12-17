import { ListLinkRow, ListSection } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

import { accountLink } from "@/app/investments/_components/investments-search";
import { toneClasses } from "@/components/change-label";
import { changeTone, formatMoney, formatPercent, formatSignedMoney } from "@/lib/format";
import type { AccountPerformance, PortfolioRange } from "@/lib/types/api";

interface AccountPerformanceListProps {
  accounts: AccountPerformance[];
  currency: string;
  range: PortfolioRange;
}

export function AccountPerformanceList({ accounts, currency, range }: AccountPerformanceListProps) {
  if (accounts.length === 0) {
    return null;
  }

  return (
    <ListSection header="Accounts">
      {accounts.map((account) => (
        <ListLinkRow
          key={account.accountId}
          to={accountLink(range, account.accountId)}
          state={{ title: account.name }}
          preventScrollReset
          title={account.name}
          subtitle={
            <span className={cn("tabular-nums", toneClasses[changeTone(account.change)])}>
              {formatSignedMoney(account.change, currency)}
              {account.changePercent === null ? null : ` (${formatPercent(account.changePercent)})`}
            </span>
          }
          trailing={
            <p className="shrink-0 type-body tabular-nums">
              {formatMoney(account.value, currency)}
            </p>
          }
        />
      ))}
    </ListSection>
  );
}
