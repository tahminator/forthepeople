import {
  ArchiveIcon,
  AtSignIcon,
  CircleCheckIcon,
  ClipboardPasteIcon,
  CopyIcon,
  ForwardIcon,
  InboxIcon,
  MailIcon,
  MailOpenIcon,
  ReplyAllIcon,
  ReplyIcon,
  ShareIcon,
  StarIcon,
  Trash2Icon,
} from "lucide-react";
import { useRef } from "react";
import type { ReactNode } from "react";

import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@forthepeople/ui/components/ui/context-menu";
import { cn } from "@forthepeople/ui/lib/utils";

import { isBin } from "@/lib/delete-forever";
import { useEmailContextActions } from "@/lib/hooks/use-email-context-actions";
import type { EmailContextTarget } from "@/lib/hooks/use-email-context-actions";
import type { ReplyMode } from "@/lib/mail-folders";

interface EmailContextMenuProps {
  target: EmailContextTarget;
  children: ReactNode;
}

type Actions = ReturnType<typeof useEmailContextActions>;

function ComposeItems({
  showOpen,
  showReplyAll,
  onOpen,
  onReply,
}: {
  showOpen: boolean;
  showReplyAll: boolean;
  onOpen: () => void;
  onReply: (mode: ReplyMode) => void;
}) {
  return (
    <>
      {showOpen ? (
        <ContextMenuItem onSelect={onOpen}>
          <MailOpenIcon />
          Open
        </ContextMenuItem>
      ) : null}
      <ContextMenuItem
        onSelect={() => {
          onReply("reply");
        }}
      >
        <ReplyIcon />
        Reply
      </ContextMenuItem>
      {showReplyAll ? (
        <ContextMenuItem
          onSelect={() => {
            onReply("reply_all");
          }}
        >
          <ReplyAllIcon />
          Reply all
        </ContextMenuItem>
      ) : null}
      <ContextMenuItem
        onSelect={() => {
          onReply("forward");
        }}
      >
        <ForwardIcon />
        Forward
      </ContextMenuItem>
    </>
  );
}

function OrganizeItems({
  isUnread,
  isStarred,
  deleteForever,
  actions,
}: {
  isUnread: boolean;
  isStarred: boolean;
  deleteForever: boolean;
  actions: Actions;
}) {
  return (
    <>
      {actions.select === undefined ? null : (
        <ContextMenuItem onSelect={actions.select}>
          <CircleCheckIcon />
          Select
        </ContextMenuItem>
      )}
      <ContextMenuItem onSelect={actions.toggleRead}>
        {isUnread ? <MailOpenIcon /> : <MailIcon />}
        {isUnread ? "Mark as read" : "Mark as unread"}
      </ContextMenuItem>
      <ContextMenuItem onSelect={actions.toggleStar}>
        <StarIcon className={cn(isStarred ? "fill-warning text-warning" : null)} />
        {isStarred ? "Remove star" : "Star"}
      </ContextMenuItem>
      {actions.canMoveToInbox ? (
        <ContextMenuItem onSelect={actions.moveToInbox}>
          <InboxIcon />
          Move to Inbox
        </ContextMenuItem>
      ) : null}
      {actions.archive === undefined ? null : (
        <ContextMenuItem onSelect={actions.archive}>
          <ArchiveIcon />
          Archive
        </ContextMenuItem>
      )}
      {actions.trash === undefined ? null : (
        <ContextMenuItem variant="destructive" onSelect={actions.trash}>
          <Trash2Icon />
          {deleteForever ? "Delete forever" : "Delete"}
        </ContextMenuItem>
      )}
    </>
  );
}

function ClipboardItems({
  hasPasteTarget,
  actions,
}: {
  hasPasteTarget: boolean;
  actions: Actions;
}) {
  return (
    <>
      <ContextMenuItem
        onSelect={() => {
          void actions.copy();
        }}
      >
        <CopyIcon />
        {actions.hasSelection ? "Copy selected text" : "Copy"}
      </ContextMenuItem>
      <ContextMenuItem
        onSelect={() => {
          void actions.copySender();
        }}
      >
        <AtSignIcon />
        Copy sender email
      </ContextMenuItem>
      <ContextMenuItem
        onSelect={() => {
          void actions.paste();
        }}
      >
        <ClipboardPasteIcon />
        {hasPasteTarget ? "Paste to search" : "Paste to reply"}
      </ContextMenuItem>
      <ContextMenuItem
        onSelect={() => {
          void actions.share();
        }}
      >
        <ShareIcon />
        Share
      </ContextMenuItem>
    </>
  );
}

export function EmailContextMenu({ target, children }: EmailContextMenuProps) {
  const actions = useEmailContextActions(target);
  const lastPointer = useRef("mouse");

  return (
    <ContextMenu onOpenChange={actions.onOpenChange}>
      <ContextMenuTrigger
        asChild
        onPointerDown={(event) => {
          lastPointer.current = event.pointerType;

          if (event.pointerType !== "mouse") {
            event.preventDefault();
          }
        }}
        onContextMenu={(event) => {
          if (event.isTrusted && lastPointer.current !== "mouse") {
            event.preventDefault();
          }
        }}
      >
        {children}
      </ContextMenuTrigger>
      <ContextMenuContent>
        <ComposeItems
          showOpen={target.showOpen === true}
          showReplyAll={target.showReplyAll === true}
          onOpen={actions.open}
          onReply={actions.reply}
        />
        <ContextMenuSeparator />
        <OrganizeItems
          isUnread={target.isUnread}
          isStarred={target.isStarred}
          deleteForever={isBin(target.folder)}
          actions={actions}
        />
        <ContextMenuSeparator />
        <ClipboardItems hasPasteTarget={target.onPaste !== undefined} actions={actions} />
      </ContextMenuContent>
    </ContextMenu>
  );
}
