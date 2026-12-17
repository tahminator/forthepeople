import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";

import { CurrencySpending } from "@/app/spending/_components/currency-spending";
import { useCategorySpending } from "@/lib/queries/summary";
import { summaryRangePhrase } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";

export function SpendingList({ hide, range }: { hide: string[]; range: SummaryRange }) {
  const spending = useCategorySpending(hide, range);

  return (
    <QueryContent
      query={spending}
      skeleton={
        <LoadingRegion label="Loading spending">
          <ListSkeleton header rows={5} leading="none" />
        </LoadingRegion>
      }
      isEmpty={(data) => data.currencies.length === 0}
      empty={<EmptyState title={`No spending ${summaryRangePhrase(range)}`} />}
    >
      {({ currencies }) =>
        currencies.map((currency) => (
          <CurrencySpending
            key={currency.currency}
            spending={currency}
            hide={hide}
            range={range}
            showCurrency={currencies.length > 1}
          />
        ))
      }
    </QueryContent>
  );
}
