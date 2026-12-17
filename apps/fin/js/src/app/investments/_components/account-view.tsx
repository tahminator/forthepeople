import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";

import { InvestmentActivity } from "@/app/investments/_components/investment-activity";
import { MarketDataNotice } from "@/app/investments/_components/market-data-notice";
import { PortfolioSummary } from "@/app/investments/_components/portfolio-summary";
import { PositionList } from "@/app/investments/_components/position-list";
import { SummaryCardSkeleton } from "@/components/skeletons";
import { usePortfolioPerformance } from "@/lib/queries/investments";
import type { PortfolioRange } from "@/lib/types/api";

export function AccountView({ range, accountId }: { range: PortfolioRange; accountId: string }) {
  const performance = usePortfolioPerformance(range, { accountId });

  return (
    <QueryContent
      query={performance}
      skeleton={
        <LoadingRegion label="Loading account">
          <SummaryCardSkeleton chart="area" change rangePicker />
          <ListSkeleton header rows={3} leading="badge" />
        </LoadingRegion>
      }
      isEmpty={(data) => data.positions.length === 0}
      empty={<EmptyState title="Nothing held here" description="Try a longer time range." />}
    >
      {(data) => (
        <>
          <MarketDataNotice status={data.marketData} />
          <PortfolioSummary title="Account value" performance={data} />
          <PositionList
            positions={data.positions}
            currency={data.currency}
            range={range}
            accountId={accountId}
          />
          <InvestmentActivity scope={{ accountId }} />
        </>
      )}
    </QueryContent>
  );
}
