import { Navigate, useParams } from "react-router";

import { ThreadDetail, ThreadDetailToolbar } from "@/app/threads/_components/thread-detail";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { ThreadDetailSkeleton } from "@/components/skeletons";
import { useBackLabel } from "@/lib/hooks/use-back-label";
import { useThread } from "@/lib/queries/threads";

function ThreadView({ threadId }: { threadId: string }) {
  const backLabel = useBackLabel("Inbox");
  const thread = useThread(threadId);

  return (
    <DetailPanel
      backLabel={backLabel}
      backTo="/"
      trailing={thread.isSuccess ? <ThreadDetailToolbar thread={thread.data} /> : null}
    >
      {thread.isSuccess ? <ThreadDetail thread={thread.data} /> : null}
      {thread.isError ? (
        <ErrorState
          title="Couldn’t load this conversation"
          error={thread.error}
          onRetry={thread.refetch}
        />
      ) : null}
      {thread.isPending ? <ThreadDetailSkeleton /> : null}
    </DetailPanel>
  );
}

export function ThreadPage() {
  const { threadId } = useParams();

  return threadId === undefined ? <Navigate to="/" replace /> : <ThreadView threadId={threadId} />;
}
