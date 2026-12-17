import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";

import { SummaryCardSkeleton } from "@/components/skeletons";

export function PortfolioSkeleton() {
  return (
    <LoadingRegion label="Loading portfolio">
      <SummaryCardSkeleton chart="area" change rangePicker />
      <ListSkeleton header rows={4} leading="badge" />
      <ListSkeleton header rows={2} leading="none" />
    </LoadingRegion>
  );
}
