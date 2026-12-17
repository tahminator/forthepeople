import { QueryContent } from "@forthepeople/ui/components/query-content";

import { EmptyList } from "@/app/_components/inbox/empty-list";
import { ThreadRows } from "@/app/_components/inbox/thread-rows";
import { MessageListSkeleton } from "@/components/skeletons";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { useThreads } from "@/lib/queries/threads";

export function ThreadList({ scope }: { scope: MailboxScope }) {
  const threads = useThreads(scope);

  return (
    <QueryContent
      query={threads}
      skeleton={<MessageListSkeleton />}
      errorTitle="Couldn’t load your mail"
      isEmpty={(data) => data.length === 0}
      empty={<EmptyList scope={scope} />}
    >
      {(data) => (
        <ThreadRows
          scope={scope}
          threads={data}
          paging={{
            hasNext: threads.hasNextPage,
            loading: threads.isFetchingNextPage,
            failed: threads.isFetchNextPageError,
            fetchNext: threads.fetchNextPage,
          }}
        />
      )}
    </QueryContent>
  );
}
