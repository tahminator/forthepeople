import { ChevronRightIcon } from "lucide-react";

import { ListLinkRow, ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Progress } from "@forthepeople/ui/components/ui/progress";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

import {
  overIndicator,
  percentSpent,
  remainingLabel,
} from "@/app/budgets/_components/budget-progress";
import { formatBudgetName, formatMoney, formatPeriod } from "@/lib/format";
import type { Budget } from "@/lib/types/api";

function BudgetRow({ budget }: { budget: Budget }) {
  const name = formatBudgetName(budget);

  return (
    <ListLinkRow to={`/budgets/${budget.id}`} state={{ title: name }} preventScrollReset>
      <span className="flex w-full flex-col gap-2 py-1">
        <span className="flex w-full items-baseline justify-between gap-3">
          <span className="min-w-0">
            <span className="block truncate type-body">{name}</span>
            <span className="block type-subheadline text-muted-foreground">
              {formatPeriod(budget.period)}
            </span>
          </span>
          <span className="flex shrink-0 items-center gap-1">
            <span
              className={cn("type-headline tabular-nums", budget.over ? "text-destructive" : null)}
            >
              {remainingLabel(budget)}
            </span>
            <ChevronRightIcon aria-hidden className="size-4 text-muted-foreground" />
          </span>
        </span>
        <Progress
          value={percentSpent(budget)}
          aria-label={`${name} spending`}
          className={budget.over ? overIndicator : undefined}
        />
        <span className="type-footnote text-muted-foreground tabular-nums">
          {formatMoney(budget.spent, budget.currency)} of{" "}
          {formatMoney(budget.amount, budget.currency)}
        </span>
      </span>
    </ListLinkRow>
  );
}

export function BudgetList({ budgets }: { budgets: Budget[] }) {
  return (
    <ListSection label="Budgets">
      {budgets.map((budget) => (
        <BudgetRow key={budget.id} budget={budget} />
      ))}
    </ListSection>
  );
}

function BudgetRowSkeleton() {
  return (
    <ListRow className="flex-col items-stretch gap-2 py-3 not-first:before:left-4">
      <div className="flex justify-between">
        <div className="flex flex-col gap-1.5">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="h-3 w-16" />
        </div>
        <Skeleton className="h-4 w-20" />
      </div>
      <Skeleton className="h-1.5 w-full" />
      <Skeleton className="h-3 w-28" />
    </ListRow>
  );
}

export function BudgetListSkeleton() {
  return (
    <ListSection>
      <BudgetRowSkeleton />
      <BudgetRowSkeleton />
    </ListSection>
  );
}
