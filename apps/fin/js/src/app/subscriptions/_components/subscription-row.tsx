import { ListLinkRow } from "@forthepeople/ui/components/list-section";

import { AccountLogo } from "@/components/account-logo";
import { InstitutionLogo } from "@/components/institution-logo";
import { formatFrequency, formatMoney } from "@/lib/format";
import { hideSearchParams } from "@/lib/search-params";
import type { Account, Subscription } from "@/lib/types/api";

interface SubscriptionRowProps {
  subscription: Subscription;
  account: Account | undefined;
  hide: string[];
}

export function SubscriptionRow({ subscription, account, hide }: SubscriptionRowProps) {
  return (
    <ListLinkRow
      to={{
        pathname: `/subscriptions/${subscription.id}`,
        search: hideSearchParams(hide).toString(),
      }}
      state={{ title: subscription.name }}
      preventScrollReset
      leading={
        <span className="flex w-10 items-center justify-center">
          {account === undefined ? (
            <InstitutionLogo url={null} />
          ) : (
            <AccountLogo account={account} />
          )}
        </span>
      }
      title={subscription.name}
      subtitle={formatFrequency(subscription.frequency)}
      trailing={
        <p className="shrink-0 type-body tabular-nums">
          {formatMoney(subscription.amount.replace(/^-/u, ""), subscription.currency)}
        </p>
      }
    />
  );
}
