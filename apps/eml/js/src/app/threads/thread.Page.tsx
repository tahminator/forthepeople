import { Navigate, useParams } from "react-router";

import { PanelPage } from "@forthepeople/ui/components/page";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { ThreadDetail, ThreadDetailToolbar } from "@/app/threads/_components/thread-detail";
import { ThreadDetailSkeleton } from "@/components/skeletons";
import { useThread } from "@/lib/queries/threads";

function ThreadView({ threadId }: { threadId: string }) {
  const backLabel = useBackLabel("Inbox");
  const thread = useThread(threadId);

  return (
    <PanelPage
      backLabel={backLabel}
      backTo="/"
      motion="zoom"
      scroll="document"
      trailing={thread.isSuccess ? <ThreadDetailToolbar thread={thread.data} /> : null}
      query={thread}
      skeleton={<ThreadDetailSkeleton />}
      errorTitle="Couldn’t load this conversation"
    >
      {(data) => <ThreadDetail thread={data} />}
    </PanelPage>
  );
}

export function ThreadPage() {
  const { threadId } = useParams();

  return threadId === undefined ? <Navigate to="/" replace /> : <ThreadView threadId={threadId} />;
}
