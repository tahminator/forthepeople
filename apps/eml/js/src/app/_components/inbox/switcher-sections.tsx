import {
  ArchiveIcon,
  CheckIcon,
  FileTextIcon,
  InboxIcon,
  LayersIcon,
  SendIcon,
  ShieldAlertIcon,
  StarIcon,
  Trash2Icon,
} from "lucide-react";
import type { ReactNode } from "react";
import { Link } from "react-router";

import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { MailboxDot } from "@/components/mailbox-dot";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { draftsPath, folderLabel, scopeName, threadFolders } from "@/lib/mail-folders";
import { mailboxTitle } from "@/lib/mailbox-links";
import type { ThreadFolder, UnreadCounts } from "@/lib/types/api";
import { cn } from "@/lib/utils";

export const folderIcons: Record<ThreadFolder, ReactNode> = {
  inbox: <InboxIcon />,
  starred: <StarIcon />,
  sent: <SendIcon />,
  archive: <ArchiveIcon />,
  spam: <ShieldAlertIcon />,
  trash: <Trash2Icon />,
};

const rowButtonClass =
  "flex min-h-13 w-full items-center gap-3 px-4 py-2 text-left outline-none focus-visible:bg-fill active:bg-fill";

const rowClass = "p-0 not-first:before:left-12";

function Leading({ children }: { children: ReactNode }) {
  return (
    <span className="flex w-5 shrink-0 justify-center text-muted-foreground [&_svg]:size-5">
      {children}
    </span>
  );
}

function UnreadBadge({ count }: { count: number | undefined }) {
  return count === undefined || count === 0 ? null : (
    <span className="type-subheadline text-muted-foreground tabular-nums">{count}</span>
  );
}

function ScopeRow({
  selected,
  onSelect,
  leading,
  label,
  count,
}: {
  selected: boolean;
  onSelect: () => void;
  leading: ReactNode;
  label: ReactNode;
  count: number | undefined;
}) {
  return (
    <ListRow className={rowClass}>
      <button type="button" className={rowButtonClass} onClick={onSelect} aria-pressed={selected}>
        <Leading>{leading}</Leading>
        <div className="min-w-0 flex-1">{label}</div>
        <UnreadBadge count={count} />
        <CheckIcon
          aria-hidden="true"
          className={cn("size-4 shrink-0 text-primary", selected ? null : "invisible")}
        />
      </button>
    </ListRow>
  );
}

interface SectionProps {
  scope: MailboxScope;
  counts: UnreadCounts | undefined;
  onDone: () => void;
}

function inboxCount(scope: MailboxScope, counts: UnreadCounts | undefined): number | undefined {
  if (scope.mailbox === null) {
    return counts?.total;
  }

  return counts?.mailboxes.find((entry) => entry.mailboxId === scope.mailbox?.id)?.threads;
}

export function MailboxesSection({ scope, counts, onDone }: SectionProps) {
  const unreadByMailbox = new Map(
    counts?.mailboxes.map((entry) => [entry.mailboxId, entry.threads]),
  );
  const choose = (mailboxId: string | null) => {
    scope.selectMailbox(mailboxId);
    onDone();
  };

  return (
    <ListSection header="Mailboxes">
      {scope.mailboxes.length > 1 ? (
        <ScopeRow
          selected={scope.mailbox === null}
          onSelect={() => {
            choose(null);
          }}
          leading={<LayersIcon />}
          label={<ListRowLabel title="All inboxes" />}
          count={counts?.total}
        />
      ) : null}
      {scope.mailboxes.map((mailbox) => (
        <ScopeRow
          key={mailbox.id}
          selected={scope.mailbox?.id === mailbox.id}
          onSelect={() => {
            choose(mailbox.id);
          }}
          leading={<MailboxDot color={mailbox.color} />}
          label={
            <ListRowLabel
              title={mailboxTitle(mailbox)}
              subtitle={mailbox.displayName === null ? undefined : mailbox.email}
            />
          }
          count={unreadByMailbox.get(mailbox.id)}
        />
      ))}
    </ListSection>
  );
}

function FolderRow({ folder, scope, counts, onDone }: SectionProps & { folder: ThreadFolder }) {
  return (
    <ScopeRow
      selected={scope.folder === folder}
      onSelect={() => {
        scope.selectFolder(folder);
        onDone();
      }}
      leading={folderIcons[folder]}
      label={<ListRowLabel title={folderLabel(folder)} />}
      count={folder === "inbox" ? inboxCount(scope, counts) : undefined}
    />
  );
}

function DraftsRow({ scope, onDone }: SectionProps) {
  return (
    <ListRow className={rowClass}>
      <Link to={draftsPath(scope.mailboxId)} className={rowButtonClass} onClick={onDone}>
        <Leading>
          <FileTextIcon />
        </Leading>
        <span className="flex-1 type-body">Drafts</span>
      </Link>
    </ListRow>
  );
}

export function FoldersSection(props: SectionProps) {
  const [inbox, starred, sent, ...rest] = threadFolders;

  return (
    <ListSection header="Folders">
      {[inbox, starred, sent].map((folder) =>
        folder === undefined ? null : <FolderRow key={folder} folder={folder} {...props} />,
      )}
      <DraftsRow {...props} />
      {rest.map((folder) => (
        <FolderRow key={folder} folder={folder} {...props} />
      ))}
    </ListSection>
  );
}

export function ManageSection({ scope, onDone }: Pick<SectionProps, "scope" | "onDone">) {
  return (
    <ListSection>
      <ListRow className="p-0">
        <Link
          to="/settings"
          state={{ backLabel: scopeName(scope.mailbox) }}
          className={cn(rowButtonClass, "text-primary")}
          onClick={onDone}
        >
          <span className="flex-1 type-body">Manage mailboxes</span>
        </Link>
      </ListRow>
    </ListSection>
  );
}
