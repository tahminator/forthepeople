import { FileEditIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { PanelPage } from "@forthepeople/ui/components/page";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { ListSkeleton } from "@forthepeople/ui/components/skeletons";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { DraftRow } from "@/app/drafts/_components/draft-row";
import { useDrafts } from "@/lib/queries/drafts";

export function DraftsPage() {
  const backLabel = useBackLabel("Back");
  const drafts = useDrafts();

  return (
    <PanelPage
      title="Drafts"
      backLabel={backLabel}
      backTo="/"
      query={drafts}
      skeleton={<ListSkeleton rows={3} leading="none" trailing={false} />}
      errorTitle="Couldn’t load drafts"
      isEmpty={(items) => items.length === 0}
      empty={
        <EmptyState
          icon={<FileEditIcon />}
          title="No drafts"
          description="Unfinished new events and edits stay here until you save or discard them."
        />
      }
    >
      {(items) => (
        <PagedListSection
          hasMore={drafts.hasNextPage}
          loadingMore={drafts.isFetchingNextPage}
          onLoadMore={drafts.fetchNextPage}
        >
          {items.map((draft) => (
            <DraftRow key={draft.id} draft={draft} />
          ))}
        </PagedListSection>
      )}
    </PanelPage>
  );
}
