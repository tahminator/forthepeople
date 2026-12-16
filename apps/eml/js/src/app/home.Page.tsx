import { MailPlusIcon } from "lucide-react";
import { Link, Outlet } from "react-router";

import { Inbox } from "@/app/_components/inbox/inbox";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { PageHeader } from "@/components/page-header";
import { MessageListSkeleton } from "@/components/skeletons";
import { Button } from "@/components/ui/button";
import { addMailboxPath } from "@/lib/mailbox-links";
import { useMailboxes } from "@/lib/queries/mailboxes";

function PendingInbox() {
  return (
    <>
      <PageHeader title="Inbox" />
      <MessageListSkeleton groups={1} />
    </>
  );
}

function InboxContent() {
  const mailboxes = useMailboxes();

  if (mailboxes.isPending) {
    return <PendingInbox />;
  }

  if (mailboxes.isError) {
    return (
      <>
        <PageHeader title="Inbox" />
        <ErrorState
          title="Couldn’t load your mailboxes"
          error={mailboxes.error}
          onRetry={mailboxes.refetch}
        />
      </>
    );
  }

  if (mailboxes.data.items.length === 0) {
    return (
      <>
        <PageHeader title="Inbox" />
        <EmptyState
          icon={<MailPlusIcon />}
          title="Add your first mailbox"
          description="Connect Gmail, Google Workspace, or any address with IMAP."
          action={
            <Button asChild>
              <Link to={addMailboxPath}>Add mailbox</Link>
            </Button>
          }
        />
      </>
    );
  }

  return <Inbox />;
}

export function HomePage() {
  return (
    <>
      <InboxContent />
      <Outlet />
    </>
  );
}
