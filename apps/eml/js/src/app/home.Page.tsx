import { MailPlusIcon } from "lucide-react";
import { Link, Outlet } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Page } from "@forthepeople/ui/components/page";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Button } from "@forthepeople/ui/components/ui/button";

import { Inbox } from "@/app/_components/inbox/inbox";
import { MessageListSkeleton } from "@/components/skeletons";
import { addMailboxPath } from "@/lib/mailbox-links";
import { useMailboxes } from "@/lib/queries/mailboxes";

function InboxContent() {
  const mailboxes = useMailboxes();

  return (
    <QueryContent
      query={mailboxes}
      skeleton={
        <Page title="Inbox">
          <MessageListSkeleton />
        </Page>
      }
      errorTitle="Couldn’t load your mailboxes"
      isEmpty={(data) => data.items.length === 0}
      empty={
        <Page title="Inbox">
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
        </Page>
      }
    >
      {() => <Inbox />}
    </QueryContent>
  );
}

export function HomePage() {
  return (
    <>
      <InboxContent />
      <Outlet />
    </>
  );
}
