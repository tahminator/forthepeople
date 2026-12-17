import { ListLinkRow, ListSection } from "@forthepeople/ui/components/list-section";

import { formatMoney, formatSpendingCategory, uncategorized } from "@/lib/format";
import { hideSearchParams } from "@/lib/search-params";
import { summaryRangeDescription } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";
import type { CategoryTotal, CurrencyCategorySpending } from "@/lib/types/api";

function share(spent: string, total: number): string {
  return `${Math.round((Number(spent) / total) * 100)}%`;
}

interface CategoryRowProps {
  total: CategoryTotal;
  currency: string;
  overall: number;
  hide: string[];
}

function CategoryRow({ total, currency, overall, hide }: CategoryRowProps) {
  const name = formatSpendingCategory(total.category);

  return (
    <ListLinkRow
      to={{
        pathname: `/spending/${total.category ?? uncategorized}`,
        search: hideSearchParams(hide).toString(),
      }}
      state={{ title: name }}
      preventScrollReset
      title={name}
      subtitle={share(total.spent, overall)}
      trailing={
        <p className="shrink-0 type-body tabular-nums">{formatMoney(total.spent, currency)}</p>
      }
    />
  );
}

export function CurrencySpending({
  spending,
  hide,
  range,
  showCurrency,
}: {
  spending: CurrencyCategorySpending;
  hide: string[];
  range: SummaryRange;
  showCurrency: boolean;
}) {
  const overall = spending.categories.reduce((sum, total) => sum + Number(total.spent), 0);

  return (
    <ListSection
      header={`${summaryRangeDescription(range)}${showCurrency ? ` · ${spending.currency}` : ""}`}
      label="Spending by category"
    >
      {spending.categories.map((total) => (
        <CategoryRow
          key={total.category ?? uncategorized}
          total={total}
          currency={spending.currency}
          overall={overall}
          hide={hide}
        />
      ))}
    </ListSection>
  );
}
