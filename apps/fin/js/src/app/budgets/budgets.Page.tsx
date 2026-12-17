import { Outlet } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Page } from "@forthepeople/ui/components/page";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { AddBudgetDialog } from "@/app/budgets/_components/add-budget-dialog";
import { AlertsCard } from "@/app/budgets/_components/alerts-card";
import { BudgetList, BudgetListSkeleton } from "@/app/budgets/_components/budget-list";
import { CustomCategoryList } from "@/app/budgets/_components/custom-category-list";
import { useBudgets } from "@/lib/queries/budgets";

function BudgetResults() {
  const budgets = useBudgets();

  return (
    <QueryContent
      query={budgets}
      skeleton={<BudgetListSkeleton />}
      isEmpty={(data) => data.length === 0}
      empty={
        <EmptyState
          title="No budgets yet"
          description="Set a monthly or weekly limit for all spending or a single category."
          action={<AddBudgetDialog size="default" />}
        />
      }
    >
      {(data) => <BudgetList budgets={data} />}
    </QueryContent>
  );
}

export function BudgetsPage() {
  return (
    <Page title="Budgets" actions={<AddBudgetDialog />}>
      <BudgetResults />
      <CustomCategoryList />
      <AlertsCard />
      <Outlet />
    </Page>
  );
}
