import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { LoadingRegion } from "@forthepeople/ui/components/skeletons";

import { portfolioRanges } from "@/app/investments/_components/investments-search";
import { MarketDataNotice } from "@/app/investments/_components/market-data-notice";
import { MarketPerformanceSummary } from "@/app/investments/_components/portfolio-summary";
import { RangePicker } from "@/components/range-picker";
import { SummaryCardSkeleton } from "@/components/skeletons";
import { usePortfolioPerformance } from "@/lib/queries/investments";
import type { InvestmentScope } from "@/lib/queries/investments";
import type { PortfolioPerformance, PortfolioRange } from "@/lib/types/api";

export function MarketPerformanceView({
  range,
  scope,
}: {
  range: PortfolioRange;
  scope: InvestmentScope;
}) {
  const performance = usePortfolioPerformance(range, scope);

  return (
    <QueryContent
      query={performance}
      skeleton={
        <LoadingRegion label="Loading market performance">
          <SummaryCardSkeleton chart="area" change rangePicker />
        </LoadingRegion>
      }
    >
      {(data) => <MarketPerformanceContent data={data} range={range} />}
    </QueryContent>
  );
}

function MarketPerformanceContent({
  data,
  range,
}: {
  data: PortfolioPerformance;
  range: PortfolioRange;
}) {
  const [position] = data.positions;
  if (position === undefined) {
    return (
      <>
        <EmptyState title="Nothing held here" description="Try a longer time range." />
        <RangePicker options={portfolioRanges} range={range} />
      </>
    );
  }

  const points = position.marketPricePoints;
  if (position.marketPriceChange === null || points.length < 2) {
    return (
      <>
        <MarketDataNotice status={data.marketData} />
        <EmptyState
          title="Market history unavailable"
          description="There isn't enough historical market pricing for this security and range."
        />
        <RangePicker options={portfolioRanges} range={range} />
      </>
    );
  }

  return (
    <>
      <MarketDataNotice status={data.marketData} />
      <MarketPerformanceSummary
        points={points}
        range={range}
        currency={data.currency}
        change={position.marketPriceChange}
        changePercent={position.marketPriceChangePercent}
      />
    </>
  );
}
