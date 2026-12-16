import { ChevronRightIcon, TriangleAlertIcon } from "lucide-react";
import { Link } from "react-router";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { mailboxPath, mailboxTitle } from "@/lib/mailbox-links";
import type { Mailbox } from "@/lib/types/api";

export function ReauthBanner({ mailboxes }: { mailboxes: Mailbox[] }) {
  const broken = mailboxes.filter((mailbox) => mailbox.status === "needs_reauth");

  if (broken.length === 0) {
    return null;
  }

  return (
    <div className="flex flex-col gap-2">
      {broken.map((mailbox) => (
        <Link
          key={mailbox.id}
          to={mailboxPath(mailbox.id)}
          state={{ backLabel: "Inbox" }}
          className="block rounded-[20px] transition-opacity outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-75"
        >
          <Alert variant="destructive" className="has-[>svg]:grid-cols-[auto_1fr_auto]">
            <TriangleAlertIcon aria-hidden="true" />
            <AlertTitle>Reconnect {mailboxTitle(mailbox)}</AlertTitle>
            <ChevronRightIcon
              aria-hidden="true"
              className="row-span-2 size-4 self-center text-muted-foreground"
            />
            <AlertDescription className="col-start-2">
              Sign in again to keep getting mail.
            </AlertDescription>
          </Alert>
        </Link>
      ))}
    </div>
  );
}
