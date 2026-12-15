import { Link, Outlet } from "react-router";

import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { PageHeader } from "@/components/page-header";
import { MessageListSkeleton } from "@/components/skeletons";
import { Button } from "@/components/ui/button";
import { addMailboxPath } from "@/lib/mailbox-links";
import { useMailboxes } from "@/lib/queries/mailboxes";

function InboxContent() {
  const mailboxes = useMailboxes();

  if (mailboxes.isPending) {
    return <MessageListSkeleton />;
  }

  if (mailboxes.isError) {
    return <ErrorState error={mailboxes.error} onRetry={mailboxes.refetch} />;
  }

  if (mailboxes.data.items.length === 0) {
    return (
      <EmptyState
        title="Add your first mailbox"
        description="Connect Gmail, Google Workspace, or any address with IMAP."
        action={
          <Button asChild>
            <Link to={addMailboxPath}>Add mailbox</Link>
          </Button>
        }
      />
    );
  }

  return (
    <EmptyState
      title="Your inbox is on its way"
      description="Reading mail comes in the next update."
    />
  );
}

export function HomePage() {
  return (
    <>
      <PageHeader title="Inbox" />
      <InboxContent />
      <Outlet />
    </>
  );
}
