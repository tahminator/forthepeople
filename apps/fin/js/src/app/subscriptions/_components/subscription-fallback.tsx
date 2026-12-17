import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { ErrorState } from "@forthepeople/ui/components/error-state";
import { ListSkeleton, LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { problemStatus } from "@forthepeople/ui/lib/errors";

import { TransactionListSkeleton } from "@/components/skeletons";

interface SubscriptionFallbackProps {
  error: unknown;
  onRetry: () => Promise<unknown>;
}

export function SubscriptionFallback({ error, onRetry }: SubscriptionFallbackProps) {
  if (error === null) {
    return (
      <>
        <LoadingRegion label="Loading subscription">
          <ListSkeleton rows={3} leading="none" subtitle={false} />
        </LoadingRegion>
        <TransactionListSkeleton />
      </>
    );
  }

  if (problemStatus(error) === 404) {
    return <EmptyState title="Subscription not found" />;
  }

  return <ErrorState error={error} onRetry={onRetry} />;
}
