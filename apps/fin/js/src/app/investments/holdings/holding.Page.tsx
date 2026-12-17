import { Outlet, useParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { useDetailTitle } from "@forthepeople/ui/lib/hooks/use-detail-title";

import { HoldingView } from "@/app/investments/_components/holding-view";
import { accountLink, portfolioLink } from "@/app/investments/_components/investments-search";
import { usePortfolioRange } from "@/app/investments/_hooks/use-portfolio-range";

export function InvestmentHoldingPage() {
  const { accountId, securityId = "" } = useParams();
  const range = usePortfolioRange();
  const title = useDetailTitle("Holding");

  return (
    <>
      <DetailPanel
        title={title}
        backLabel={accountId === undefined ? "Investments" : "Account"}
        backTo={accountId === undefined ? portfolioLink(range) : accountLink(range, accountId)}
      >
        <HoldingView range={range} scope={{ accountId, securityId }} />
      </DetailPanel>
      <Outlet />
    </>
  );
}
