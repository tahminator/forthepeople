import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Card, CardContent, CardHeader, CardTitle } from "@forthepeople/ui/components/ui/card";

import { ActivityContentSkeleton } from "@/app/_components/home/activity-skeleton";
import { CashFlowChart } from "@/app/_components/home/cash-flow-chart";
import { SpendingPie } from "@/app/_components/home/spending-pie";
import { RangePicker } from "@/components/range-picker";
import { useSummaryRange } from "@/lib/hooks/use-summary-range";
import { useCashFlow, useCategorySpending } from "@/lib/queries/summary";
import { hideSearchParams } from "@/lib/search-params";
import { summaryRanges, summaryRangePhrase } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";

interface ActivityCurrenciesProps {
  hide: string[];
  range: SummaryRange;
  cashFlow: NonNullable<ReturnType<typeof useCashFlow>["data"]>;
  spending: NonNullable<ReturnType<typeof useCategorySpending>["data"]>;
}

function ActivityCurrencies({ hide, range, cashFlow, spending }: ActivityCurrenciesProps) {
  const currencies = [
    ...new Set([
      ...cashFlow.currencies.map((flow) => flow.currency),
      ...spending.currencies.map((total) => total.currency),
    ]),
  ].toSorted();

  if (currencies.length === 0) {
    return (
      <p className="py-8 text-center type-body text-muted-foreground">
        No activity {summaryRangePhrase(range)}
      </p>
    );
  }

  return currencies.map((currency) => (
    <section key={currency} aria-label={currency} className="flex flex-col gap-2">
      {currencies.length > 1 ? (
        <p className="type-footnote font-semibold text-muted-foreground">{currency}</p>
      ) : null}
      <div className="grid grid-cols-3 gap-4">
        <CashFlowChart
          className="col-span-2"
          flow={cashFlow.currencies.find((flow) => flow.currency === currency)}
          currency={currency}
        />
        <SpendingPie
          spending={spending.currencies.find((total) => total.currency === currency)}
          currency={currency}
          to={{ pathname: "/spending", search: hideSearchParams(hide).toString() }}
        />
      </div>
    </section>
  ));
}

function ActivityContent({ hide, range }: { hide: string[]; range: SummaryRange }) {
  const cashFlow = useCashFlow(hide, range);
  const spending = useCategorySpending(hide, range);

  return (
    <QueryContent query={cashFlow} skeleton={<ActivityContentSkeleton />}>
      {(flow) => (
        <QueryContent query={spending} skeleton={<ActivityContentSkeleton />}>
          {(totals) => (
            <ActivityCurrencies hide={hide} range={range} cashFlow={flow} spending={totals} />
          )}
        </QueryContent>
      )}
    </QueryContent>
  );
}

export function ActivityCard({ excludeAccountId }: { excludeAccountId: string[] }) {
  const { range, setRange } = useSummaryRange();

  return (
    <Card>
      <CardHeader>
        <CardTitle>Cash flow & spending</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <ActivityContent hide={excludeAccountId} range={range} />
        <RangePicker options={summaryRanges} range={range} onSelect={setRange} />
      </CardContent>
    </Card>
  );
}
