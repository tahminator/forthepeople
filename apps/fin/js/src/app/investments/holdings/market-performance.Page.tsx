import { useParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { useDetailTitle } from "@forthepeople/ui/lib/hooks/use-detail-title";

import { holdingLink } from "@/app/investments/_components/investments-search";
import { MarketPerformanceView } from "@/app/investments/_components/market-performance-view";
import { usePortfolioRange } from "@/app/investments/_hooks/use-portfolio-range";

export function InvestmentMarketPerformancePage() {
  const { accountId, securityId = "" } = useParams();
  const range = usePortfolioRange();
  const title = useDetailTitle("Market performance");

  return (
    <DetailPanel
      title={title}
      backLabel="Holding"
      backTo={holdingLink(range, securityId, accountId)}
    >
      <MarketPerformanceView range={range} scope={{ accountId, securityId }} />
    </DetailPanel>
  );
}
