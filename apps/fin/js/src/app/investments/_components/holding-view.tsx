import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";

import { InvestmentActivity } from "@/app/investments/_components/investment-activity";
import { MarketDataNotice } from "@/app/investments/_components/market-data-notice";
import { PortfolioSummary } from "@/app/investments/_components/portfolio-summary";
import { PositionDetails } from "@/app/investments/_components/position-details";
import { SummaryCardSkeleton } from "@/components/skeletons";
import { usePortfolioPerformance } from "@/lib/queries/investments";
import type { InvestmentScope } from "@/lib/queries/investments";
import type { PortfolioPerformance, PortfolioRange } from "@/lib/types/api";

export function HoldingView({ range, scope }: { range: PortfolioRange; scope: InvestmentScope }) {
  const performance = usePortfolioPerformance(range, scope);

  return (
    <QueryContent
      query={performance}
      skeleton={
        <LoadingRegion label="Loading holding">
          <SummaryCardSkeleton chart="area" change rangePicker />
          <ListSkeleton header rows={4} leading="none" subtitle={false} />
        </LoadingRegion>
      }
    >
      {(data) => <HoldingContent data={data} range={range} scope={scope} />}
    </QueryContent>
  );
}

interface HoldingContentProps {
  data: PortfolioPerformance;
  range: PortfolioRange;
  scope: InvestmentScope;
}

function HoldingContent({ data, range, scope }: HoldingContentProps) {
  const [position] = data.positions;
  if (position === undefined) {
    return <EmptyState title="Nothing held here" description="Try a longer time range." />;
  }

  return (
    <>
      <MarketDataNotice status={data.marketData} />
      <PortfolioSummary
        title={position.securityType === "cash" ? "Cash" : (position.name ?? "Holding")}
        performance={data}
      />
      <PositionDetails
        position={position}
        currency={data.currency}
        range={range}
        accountId={scope.accountId}
      />
      <InvestmentActivity scope={scope} />
    </>
  );
}
