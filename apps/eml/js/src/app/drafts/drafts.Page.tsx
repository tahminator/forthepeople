import { InboxHeader } from "@/app/_components/inbox/inbox-header";
import { DraftList } from "@/app/drafts/_components/draft-list";
import { useMailboxScope } from "@/lib/hooks/use-mailbox-scope";

export function DraftsPage() {
  const scope = useMailboxScope();
  const mailbox = scope.mailboxId ?? "all";

  return (
    <div className="flex flex-1 flex-col gap-3">
      <InboxHeader scope={scope} subtitle="Drafts" />
      <DraftList key={mailbox} scope={mailbox} />
    </div>
  );
}
