import { QueryContent } from "@forthepeople/ui/components/query-content";

import { AccountPerformanceList } from "@/app/investments/_components/account-performance-list";
import { EmptyPortfolio } from "@/app/investments/_components/empty-portfolio";
import { InvestmentActivity } from "@/app/investments/_components/investment-activity";
import { MarketDataNotice } from "@/app/investments/_components/market-data-notice";
import { PortfolioSkeleton } from "@/app/investments/_components/portfolio-skeleton";
import { PortfolioSummary } from "@/app/investments/_components/portfolio-summary";
import { PositionList } from "@/app/investments/_components/position-list";
import { usePortfolioPerformance } from "@/lib/queries/investments";
import type { PortfolioRange } from "@/lib/types/api";

export function PortfolioView({ range }: { range: PortfolioRange }) {
  const performance = usePortfolioPerformance(range, {});

  return (
    <QueryContent
      query={performance}
      skeleton={<PortfolioSkeleton />}
      isEmpty={(data) => data.positions.length === 0}
      empty={<EmptyPortfolio />}
    >
      {(data) => (
        <>
          <MarketDataNotice status={data.marketData} />
          <PortfolioSummary title="Portfolio" performance={data} />
          <PositionList positions={data.positions} currency={data.currency} range={range} />
          <AccountPerformanceList accounts={data.accounts} currency={data.currency} range={range} />
          <InvestmentActivity scope={{}} />
        </>
      )}
    </QueryContent>
  );
}
