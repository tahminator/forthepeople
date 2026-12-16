import { EmptyList } from "@/app/_components/inbox/empty-list";
import { ThreadRows } from "@/app/_components/inbox/thread-rows";
import { ErrorState } from "@/components/error-state";
import { MessageListSkeleton } from "@/components/skeletons";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { useThreads } from "@/lib/queries/threads";

export function ThreadList({ scope }: { scope: MailboxScope }) {
  const threads = useThreads(scope);

  if (threads.isPending) {
    return <MessageListSkeleton groups={1} />;
  }

  if (threads.isError) {
    return (
      <ErrorState title="Couldn’t load your mail" error={threads.error} onRetry={threads.refetch} />
    );
  }

  if (threads.data.length === 0) {
    return <EmptyList scope={scope} />;
  }

  return (
    <ThreadRows
      scope={scope}
      threads={threads.data}
      paging={{
        hasNext: threads.hasNextPage,
        loading: threads.isFetchingNextPage,
        failed: threads.isFetchNextPageError,
        fetchNext: threads.fetchNextPage,
      }}
    />
  );
}
