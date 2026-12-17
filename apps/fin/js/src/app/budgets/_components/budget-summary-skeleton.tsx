import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";

import { SummaryCardSkeleton } from "@/components/skeletons";

export function BudgetSummarySkeleton() {
  return (
    <LoadingRegion label="Loading budget">
      <SummaryCardSkeleton />
      <ListSkeleton header rows={4} leading="badge" />
    </LoadingRegion>
  );
}
