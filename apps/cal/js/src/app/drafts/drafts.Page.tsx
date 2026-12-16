import { FileEditIcon } from "lucide-react";

import { DraftRow } from "@/app/drafts/_components/draft-row";
import { DetailPanel } from "@/components/detail-panel";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { ListSection } from "@/components/list-section";
import { LoadMoreButton } from "@/components/load-more-button";
import { DetailListSkeleton } from "@/components/skeletons";
import { useBackLabel } from "@/lib/hooks/use-back-label";
import { useDrafts } from "@/lib/queries/drafts";

function DraftsBody() {
  const drafts = useDrafts();

  if (drafts.isPending) {
    return <DetailListSkeleton />;
  }

  if (drafts.isError) {
    return (
      <ErrorState title="Couldn’t load drafts" error={drafts.error} onRetry={drafts.refetch} />
    );
  }

  if (drafts.data.length === 0) {
    return (
      <EmptyState
        icon={<FileEditIcon />}
        title="No drafts"
        description="Unfinished new events and edits stay here until you save or discard them."
      />
    );
  }

  return (
    <>
      <ListSection>
        {drafts.data.map((draft) => (
          <DraftRow key={draft.id} draft={draft} />
        ))}
      </ListSection>
      {drafts.hasNextPage ? (
        <LoadMoreButton loading={drafts.isFetchingNextPage} onLoadMore={drafts.fetchNextPage} />
      ) : null}
    </>
  );
}

export function DraftsPage() {
  const backLabel = useBackLabel("Back");

  return (
    <DetailPanel title="Drafts" backLabel={backLabel} backTo="/">
      <DraftsBody />
    </DetailPanel>
  );
}
