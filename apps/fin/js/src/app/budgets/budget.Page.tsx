import { Outlet, useParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { useDetailTitle } from "@forthepeople/ui/lib/hooks/use-detail-title";

import { BudgetPeriods } from "@/app/budgets/_components/budget-periods";
import { BudgetSummarySkeleton } from "@/app/budgets/_components/budget-summary-skeleton";
import { EditBudgetButton } from "@/app/budgets/_components/edit-budget-button";
import { formatBudgetName } from "@/lib/format";
import { useBudget, useBudgetHistory } from "@/lib/queries/budgets";

function BudgetView({ budgetId }: { budgetId: string }) {
  const budget = useBudget(budgetId);
  const history = useBudgetHistory(budgetId);
  const fallbackTitle = useDetailTitle("Budget");
  const found = budget.data ?? null;

  return (
    <DetailPanel
      title={found === null ? fallbackTitle : formatBudgetName(found)}
      backLabel="Budgets"
      backTo="/budgets"
      trailing={found === null ? undefined : <EditBudgetButton budget={found} />}
    >
      <QueryContent query={budget} skeleton={<BudgetSummarySkeleton />}>
        {(data) =>
          data === null ? (
            <EmptyState title="Budget not found" description="It may have been deleted." />
          ) : (
            <QueryContent query={history} skeleton={<BudgetSummarySkeleton />}>
              {(points) => <BudgetPeriods budget={data} history={points ?? []} />}
            </QueryContent>
          )
        }
      </QueryContent>
    </DetailPanel>
  );
}

export function BudgetPage() {
  const { budgetId = "" } = useParams();

  return (
    <>
      <BudgetView budgetId={budgetId} />
      <Outlet />
    </>
  );
}
