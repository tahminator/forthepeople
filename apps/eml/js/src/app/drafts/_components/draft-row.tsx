import { ListLinkRow } from "@forthepeople/ui/components/list-section";

import { MailboxDot } from "@/components/mailbox-dot";
import { formatListTime } from "@/lib/list-time";
import { formatRecipientList } from "@/lib/recipients";
import type { DraftSummary, MailboxColor } from "@/lib/types/api";

interface DraftRowProps {
  draft: DraftSummary;
  now: number;
  dotColor: MailboxColor | null;
}

export function DraftRow({ draft, now, dotColor }: DraftRowProps) {
  const recipients =
    draft.to.length === 0 ? "No recipients" : `To: ${formatRecipientList(draft.to)}`;

  return (
    <ListLinkRow to={`/compose/${draft.id}`} state={{ backLabel: "Drafts" }}>
      <span className="flex min-w-0 flex-1 flex-col gap-0.5 py-1">
        <div className="flex items-center gap-2">
          {dotColor === null ? null : <MailboxDot color={dotColor} />}
          <span className="min-w-0 flex-1 truncate type-body font-semibold">{recipients}</span>
          <time
            dateTime={draft.updatedAt}
            className="shrink-0 type-subheadline text-muted-foreground"
          >
            {formatListTime(draft.updatedAt, now)}
          </time>
        </div>
        <div className="truncate type-subheadline">
          {draft.subject.length > 0 ? draft.subject : "(no subject)"}
        </div>
        {draft.snippet.length > 0 ? (
          <div className="line-clamp-2 type-subheadline text-muted-foreground">{draft.snippet}</div>
        ) : null}
      </span>
    </ListLinkRow>
  );
}
