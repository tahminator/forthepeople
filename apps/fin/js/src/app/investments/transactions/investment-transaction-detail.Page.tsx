import { useParams } from "react-router";

import { PanelPage } from "@forthepeople/ui/components/page";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";
import { useDetailTitle } from "@forthepeople/ui/lib/hooks/use-detail-title";

import { InvestmentTransactionDetail } from "@/app/investments/_components/investment-transaction-detail";
import { portfolioLink } from "@/app/investments/_components/investments-search";
import { usePortfolioRange } from "@/app/investments/_hooks/use-portfolio-range";
import { useInvestmentTransaction } from "@/lib/queries/investments";

export function InvestmentTransactionDetailPage() {
  const { transactionId = "" } = useParams();
  const range = usePortfolioRange();
  const title = useDetailTitle("Investment activity");
  const transaction = useInvestmentTransaction(transactionId);

  return (
    <PanelPage
      title={title}
      backLabel="Investments"
      backTo={portfolioLink(range)}
      query={transaction}
      skeleton={<DetailListSkeleton sections={[1, 8, 5]} />}
    >
      {(data) => <InvestmentTransactionDetail data={data} />}
    </PanelPage>
  );
}
