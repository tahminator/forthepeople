import { DraftRow } from "@/app/drafts/_components/draft-row";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { ListSection } from "@/components/list-section";
import { LoadMoreButton } from "@/components/load-more-button";
import { MessageListSkeleton } from "@/components/skeletons";
import { useNow } from "@/lib/hooks/use-now";
import { useOnVisible } from "@/lib/hooks/use-on-visible";
import { useDrafts } from "@/lib/queries/drafts";
import { useMailboxes } from "@/lib/queries/mailboxes";

export function DraftList({ scope }: { scope: string }) {
  const drafts = useDrafts(scope);
  const mailboxes = useMailboxes();
  const now = useNow();
  const sentinel = useOnVisible<HTMLDivElement>(() => {
    if (!drafts.isFetchingNextPage) {
      void drafts.fetchNextPage();
    }
  }, drafts.hasNextPage);

  if (drafts.isPending || mailboxes.isPending) {
    return <MessageListSkeleton groups={1} />;
  }

  if (drafts.isError) {
    return <ErrorState error={drafts.error} onRetry={drafts.refetch} />;
  }

  if (drafts.data.length === 0) {
    return (
      <EmptyState title="No drafts" description="Messages you start but don’t send show up here." />
    );
  }

  const colors = new Map(mailboxes.data?.items.map((mailbox) => [mailbox.id, mailbox.color]));

  return (
    <ListSection label="Drafts">
      {drafts.data.map((draft) => (
        <DraftRow
          key={draft.id}
          draft={draft}
          now={now}
          dotColor={scope === "all" ? (colors.get(draft.mailboxId) ?? null) : null}
        />
      ))}
      {drafts.hasNextPage ? (
        <li>
          <div ref={sentinel}>
            <LoadMoreButton loading={drafts.isFetchingNextPage} onLoadMore={drafts.fetchNextPage} />
          </div>
        </li>
      ) : null}
    </ListSection>
  );
}
