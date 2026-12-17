import { RepeatIcon } from "lucide-react";

import { ListLinkRow, ListSection } from "@forthepeople/ui/components/list-section";

import { formatMoney } from "@/lib/format";
import { useSubscriptions } from "@/lib/queries/subscriptions";
import { hideSearchParams } from "@/lib/search-params";

export function SubscriptionsRow({ hide }: { hide: string[] }) {
  const subscriptions = useSubscriptions(hide);
  const currencies = (subscriptions.data?.currencies ?? []).filter(
    (currency) => currency.active.length > 0,
  );

  if (currencies.length === 0) {
    return null;
  }

  return (
    <ListSection>
      <ListLinkRow
        to={{ pathname: "/subscriptions", search: hideSearchParams(hide).toString() }}
        preventScrollReset
        leading={
          <span className="flex size-10 items-center justify-center rounded-xl bg-primary/15 text-primary [&_svg]:size-5">
            <RepeatIcon />
          </span>
        }
        title="Subscriptions"
        trailing={
          <p className="shrink-0 type-body text-muted-foreground tabular-nums">
            {currencies
              .map((currency) => `${formatMoney(currency.monthlyTotal, currency.currency)}/mo`)
              .join(" · ")}
          </p>
        }
        chevron
      />
    </ListSection>
  );
}
