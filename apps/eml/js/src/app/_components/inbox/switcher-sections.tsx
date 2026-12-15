import {
  ArchiveIcon,
  ArrowDownIcon,
  ArrowUpIcon,
  CheckIcon,
  FileTextIcon,
  GripVerticalIcon,
  InboxIcon,
  LayersIcon,
  SendIcon,
  ShieldAlertIcon,
  StarIcon,
  Trash2Icon,
} from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { Link } from "react-router";

import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { MailboxDot } from "@/components/mailbox-dot";
import type { MailboxScope } from "@/lib/hooks/use-mailbox-scope";
import { draftsPath, folderLabel, scopeName, threadFolders } from "@/lib/mail-folders";
import { useMailboxReorder } from "@/lib/queries/mailboxes";
import type { Mailbox, ThreadFolder, UnreadCounts } from "@/lib/types/api";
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

const moveButtonClass =
  "relative flex size-7 shrink-0 items-center justify-center rounded-full text-primary transition-[opacity,transform,background-color] duration-150 outline-none after:absolute after:-inset-2 hover:bg-accent focus-visible:ring-4 focus-visible:ring-ring/35 active:not-disabled:scale-[0.97] active:not-disabled:opacity-70 disabled:pointer-events-none disabled:opacity-40 [&_svg]:size-4";

function ReorderScopeRow({
  mailbox,
  index,
  total,
  drag,
  onMove,
}: {
  mailbox: Mailbox;
  index: number;
  total: number;
  drag: { isDragging: boolean; isOver: boolean; handlers: ComponentProps<"li"> };
  onMove: (index: number, delta: -1 | 1) => void;
}) {
  const title = mailbox.displayName ?? mailbox.email;

  return (
    <ListRow
      className={cn(
        rowClass,
        "cursor-grab px-4 select-none active:cursor-grabbing",
        drag.isDragging ? "opacity-50" : null,
        drag.isOver ? "bg-fill/60" : null,
      )}
      {...drag.handlers}
    >
      <Leading>
        <GripVerticalIcon aria-hidden="true" />
      </Leading>
      <MailboxDot color={mailbox.color} />
      <ListRowLabel
        title={title}
        subtitle={mailbox.displayName === null ? undefined : mailbox.email}
      />
      <div className="flex shrink-0 items-center gap-1">
        {([-1, 1] as const).map((delta) => (
          <button
            key={delta}
            type="button"
            className={moveButtonClass}
            disabled={delta === -1 ? index === 0 : index === total - 1}
            aria-label={`Move ${title} ${delta === -1 ? "up" : "down"}`}
            onClick={() => {
              onMove(index, delta);
            }}
          >
            {delta === -1 ? (
              <ArrowUpIcon aria-hidden="true" />
            ) : (
              <ArrowDownIcon aria-hidden="true" />
            )}
          </button>
        ))}
      </div>
    </ListRow>
  );
}

export function MailboxesSection({ scope, counts, onDone }: SectionProps) {
  const reorder = useMailboxReorder(scope.mailboxes);
  const unreadByMailbox = new Map(
    counts?.mailboxes.map((entry) => [entry.mailboxId, entry.threads]),
  );
  const choose = (mailboxId: string | null) => {
    scope.selectMailbox(mailboxId);
    onDone();
  };
  const header =
    scope.mailboxes.length > 1 ? (
      <span className="flex items-center justify-between">
        <span>Mailboxes</span>
        <button
          type="button"
          onClick={reorder.toggle}
          className="relative py-0.5 type-footnote font-medium text-primary normal-case outline-none after:absolute after:-inset-x-2 after:-inset-y-2 focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-70"
        >
          {reorder.reordering ? "Done" : "Reorder"}
        </button>
      </span>
    ) : (
      "Mailboxes"
    );

  return (
    <ListSection header={header}>
      {reorder.reordering ? (
        scope.mailboxes.map((mailbox, index) => (
          <ReorderScopeRow
            key={mailbox.id}
            mailbox={mailbox}
            index={index}
            total={scope.mailboxes.length}
            drag={reorder.dragItem(mailbox.id)}
            onMove={reorder.move}
          />
        ))
      ) : (
        <>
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
                  title={mailbox.displayName ?? mailbox.email}
                  subtitle={mailbox.displayName === null ? undefined : mailbox.email}
                />
              }
              count={unreadByMailbox.get(mailbox.id)}
            />
          ))}
        </>
      )}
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
