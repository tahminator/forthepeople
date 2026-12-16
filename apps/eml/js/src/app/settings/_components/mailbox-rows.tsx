import {
  ArrowDownIcon,
  ArrowUpIcon,
  ChevronRightIcon,
  GripVerticalIcon,
  PlusIcon,
} from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { Link } from "react-router";

import { ListRow, ListRowLabel } from "@/components/list-section";
import { MailboxDot } from "@/components/mailbox-dot";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { addMailboxPath, mailboxPath, mailboxTitle } from "@/lib/mailbox-links";
import type { Mailbox } from "@/lib/types/api";
import { cn } from "@/lib/utils";

export const mailboxRowClassName = "not-first:before:left-11";

const linkClassName = "flex min-h-13 w-full items-center gap-3 px-4 py-2";

export function MailboxRowLeading({ children }: { children: ReactNode }) {
  return <span className="flex w-4 shrink-0 justify-center">{children}</span>;
}

function MailboxBadge({ mailbox }: { mailbox: Mailbox }) {
  if (mailbox.status === "needs_reauth") {
    return <Badge variant="destructive">Reconnect</Badge>;
  }

  if (mailbox.isDefault) {
    return <Badge variant="secondary">Default</Badge>;
  }

  return null;
}

export function MailboxRow({ mailbox }: { mailbox: Mailbox }) {
  return (
    <ListRow className={cn("p-0", mailboxRowClassName)}>
      <Link
        to={mailboxPath(mailbox.id)}
        preventScrollReset
        className={cn(linkClassName, "outline-none focus-visible:bg-fill active:bg-fill")}
      >
        <MailboxRowLeading>
          <MailboxDot color={mailbox.color} />
        </MailboxRowLeading>
        <ListRowLabel
          title={mailboxTitle(mailbox)}
          subtitle={mailbox.displayName === null ? undefined : mailbox.email}
        />
        <MailboxBadge mailbox={mailbox} />
        <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      </Link>
    </ListRow>
  );
}

interface ReorderMailboxRowProps {
  mailbox: Mailbox;
  index: number;
  total: number;
  drag: {
    isDragging: boolean;
    isOver: boolean;
    handlers: ComponentProps<"li">;
  };
  onMove: (index: number, delta: -1 | 1) => void;
}

export function ReorderMailboxRow({ mailbox, index, total, drag, onMove }: ReorderMailboxRowProps) {
  const title = mailboxTitle(mailbox);

  return (
    <ListRow
      className={cn(
        mailboxRowClassName,
        "cursor-grab select-none active:cursor-grabbing",
        drag.isDragging ? "opacity-50" : null,
        drag.isOver ? "bg-fill/60" : null,
      )}
      {...drag.handlers}
    >
      <MailboxRowLeading>
        <GripVerticalIcon className="size-4 text-muted-foreground" aria-hidden="true" />
      </MailboxRowLeading>
      <MailboxDot color={mailbox.color} />
      <ListRowLabel
        title={title}
        subtitle={mailbox.displayName === null ? undefined : mailbox.email}
      />
      <div className="flex shrink-0 items-center gap-1">
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          disabled={index === 0}
          aria-label={`Move ${title} up`}
          onClick={() => {
            onMove(index, -1);
          }}
        >
          <ArrowUpIcon aria-hidden="true" />
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          disabled={index === total - 1}
          aria-label={`Move ${title} down`}
          onClick={() => {
            onMove(index, 1);
          }}
        >
          <ArrowDownIcon aria-hidden="true" />
        </Button>
      </div>
    </ListRow>
  );
}

export function AddMailboxRow({ atLimit }: { atLimit: boolean }) {
  const content = (
    <>
      <MailboxRowLeading>
        <PlusIcon className="size-4" aria-hidden="true" />
      </MailboxRowLeading>
      <span className="flex-1 type-body">Add mailbox</span>
    </>
  );

  return (
    <ListRow className={cn("p-0", mailboxRowClassName)}>
      {atLimit ? (
        <span aria-disabled="true" className={cn(linkClassName, "text-muted-foreground")}>
          {content}
        </span>
      ) : (
        <Link
          to={addMailboxPath}
          preventScrollReset
          className={cn(
            linkClassName,
            "text-primary outline-none focus-visible:bg-fill active:bg-fill",
          )}
        >
          {content}
        </Link>
      )}
    </ListRow>
  );
}
