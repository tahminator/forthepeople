import { Outlet } from "react-router";

import { Page } from "@forthepeople/ui/components/page";

import { PortfolioView } from "@/app/investments/_components/portfolio-view";
import { usePortfolioRange } from "@/app/investments/_hooks/use-portfolio-range";

export function InvestmentsPage() {
  const range = usePortfolioRange();

  return (
    <Page title="Investments">
      <PortfolioView range={range} />
      <Outlet />
    </Page>
  );
}
