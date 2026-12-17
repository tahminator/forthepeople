import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { useNow } from "@forthepeople/ui/lib/hooks/use-now";

import { DraftRow } from "@/app/drafts/_components/draft-row";
import { NoDrafts } from "@/app/drafts/_components/no-drafts";
import { MessageListSkeleton } from "@/components/skeletons";
import { useDrafts } from "@/lib/queries/drafts";
import { useMailboxes } from "@/lib/queries/mailboxes";

export function DraftList({ scope }: { scope: string }) {
  const drafts = useDrafts(scope);
  const mailboxes = useMailboxes();
  const now = useNow();
  const colors = new Map(mailboxes.data?.items.map((mailbox) => [mailbox.id, mailbox.color]));

  return (
    <QueryContent
      query={drafts}
      skeleton={<MessageListSkeleton avatars={false} />}
      errorTitle="Couldn’t load drafts"
      isEmpty={(data) => data.length === 0}
      empty={<NoDrafts />}
    >
      {(data) => (
        <PagedListSection
          label="Drafts"
          hasMore={drafts.hasNextPage}
          loadingMore={drafts.isFetchingNextPage}
          onLoadMore={drafts.fetchNextPage}
          autoLoad
        >
          {data.map((draft) => (
            <DraftRow
              key={draft.id}
              draft={draft}
              now={now}
              dotColor={scope === "all" ? (colors.get(draft.mailboxId) ?? null) : null}
            />
          ))}
        </PagedListSection>
      )}
    </QueryContent>
  );
}
