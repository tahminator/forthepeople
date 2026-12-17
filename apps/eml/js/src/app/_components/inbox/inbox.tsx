import { SearchField } from "@forthepeople/ui/components/search-field";
import type { SearchDirective } from "@forthepeople/ui/components/search-field";

import { FilterChips } from "@/app/_components/inbox/filter-chips";
import { InboxHeader } from "@/app/_components/inbox/inbox-header";
import { ReauthBanner } from "@/app/_components/inbox/reauth-banner";
import { ThreadList } from "@/app/_components/inbox/thread-list";
import { useMailboxScope } from "@/lib/hooks/use-mailbox-scope";

const mailDirectives: readonly SearchDirective[] = [
  { token: "from:", label: "From sender" },
  { token: "to:", label: "To recipient" },
  { token: "cc:", label: "Cc recipient" },
  { token: "subject:", label: "Subject" },
  { token: "contains:image", label: "Contains image" },
  { token: "contains:pdf", label: "Contains PDF" },
  { token: "has:attachment", label: "Has attachment" },
  { token: "is:important", label: "Important" },
  { token: "is:unread", label: "Unread" },
  { token: "filename:", label: "Attachment filename" },
  { token: "newer_than:7d", label: "Newer than 7 days" },
  { token: "before:", label: "Before date", hint: "YYYY-MM-DD" },
  { token: "larger:1M", label: "Larger than 1MB" },
  { token: "-from:", label: "Exclude sender", hint: "exclude" },
];

export function Inbox() {
  const scope = useMailboxScope();

  return (
    <div className="flex flex-1 flex-col gap-4">
      <InboxHeader scope={scope} />
      <SearchField
        committed={scope.q}
        onCommit={scope.setQuery}
        label="Search mail"
        placeholder="Search mail (from:, subject:, contains:image…)"
        directives={mailDirectives}
      />
      <FilterChips scope={scope} />
      <ReauthBanner mailboxes={scope.mailboxes} />
      <ThreadList scope={scope} />
    </div>
  );
}
