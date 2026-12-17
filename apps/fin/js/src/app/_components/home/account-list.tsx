import { EyeIcon, EyeOffIcon } from "lucide-react";

import { ListLinkRow, ListRowLabel } from "@forthepeople/ui/components/list-section";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { AccountIcon } from "@/components/account-icon";
import { InstitutionLogo } from "@/components/institution-logo";
import { formatMoney } from "@/lib/format";
import type { Account } from "@/lib/types/api";

interface AccountRowProps {
  account: Account;
  hidden: boolean;
  otherAccountIds: string[];
  onToggle: (accountId: string) => void;
}

function AccountRow({ account, hidden, otherAccountIds, onToggle }: AccountRowProps) {
  const details = [account.institutionName, account.subtype ?? account.type]
    .filter((detail) => detail !== null)
    .join(" · ");

  return (
    <ListLinkRow
      to={{
        pathname: "/transactions",
        search: new URLSearchParams(otherAccountIds.map((id) => ["hide", id])).toString(),
      }}
      leading={
        <div className={cn("relative transition-opacity", hidden ? "opacity-40" : null)}>
          <span className="flex size-8 items-center justify-center rounded-full bg-muted text-muted-foreground">
            <AccountIcon account={account} />
          </span>
          <InstitutionLogo
            url={account.institutionLogoUrl}
            className="absolute -right-1 -bottom-1 size-4 bg-card ring-2 ring-card [&_svg]:size-2.5"
          />
        </div>
      }
      accessory={<AccountToggle account={account} hidden={hidden} onToggle={onToggle} />}
    >
      <div
        className={cn(
          "flex min-w-0 flex-1 items-center gap-3 transition-opacity",
          hidden ? "opacity-40" : null,
        )}
      >
        <ListRowLabel
          title={
            <>
              {account.displayName}
              {account.mask === null ? null : (
                <span className="text-muted-foreground"> ••{account.mask}</span>
              )}
            </>
          }
          subtitle={<span className="capitalize">{details}</span>}
        />
        <p className="shrink-0 type-body tabular-nums">
          {account.currentBalance === null
            ? "—"
            : formatMoney(account.currentBalance, account.currency)}
        </p>
      </div>
    </ListLinkRow>
  );
}

interface AccountToggleProps {
  account: Account;
  hidden: boolean;
  onToggle: (accountId: string) => void;
}

function AccountToggle({ account, hidden, onToggle }: AccountToggleProps) {
  return (
    <Button
      variant="ghost"
      size="icon"
      className="ml-1 shrink-0 text-muted-foreground aria-pressed:text-primary"
      aria-label={hidden ? `Show ${account.displayName}` : `Hide ${account.displayName}`}
      aria-pressed={hidden}
      onClick={() => {
        onToggle(account.id);
      }}
    >
      {hidden ? <EyeOffIcon /> : <EyeIcon />}
    </Button>
  );
}

interface AccountListProps {
  accounts: Account[];
  filterAccountIds: string[];
  hiddenAccountIds: string[];
  onToggleAccount: (accountId: string) => void;
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
}

export function AccountList({
  accounts,
  filterAccountIds,
  hiddenAccountIds,
  onToggleAccount,
  hasMore,
  loadingMore,
  onLoadMore,
}: AccountListProps) {
  return (
    <PagedListSection
      header="Accounts"
      footer="Hidden accounts are left out of the totals above."
      hasMore={hasMore}
      loadingMore={loadingMore}
      onLoadMore={onLoadMore}
    >
      {accounts.map((account) => (
        <AccountRow
          key={account.id}
          account={account}
          hidden={hiddenAccountIds.includes(account.id)}
          otherAccountIds={filterAccountIds.filter((id) => id !== account.id)}
          onToggle={onToggleAccount}
        />
      ))}
    </PagedListSection>
  );
}
