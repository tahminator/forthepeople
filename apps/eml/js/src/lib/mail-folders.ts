import { mailboxTitle } from "@/lib/mailbox-links";
import type { Mailbox, MoveTarget, ThreadFolder } from "@/lib/types/api";

export const threadFolders: readonly ThreadFolder[] = [
  "inbox",
  "starred",
  "sent",
  "archive",
  "spam",
  "trash",
];

const folderLabels: Record<ThreadFolder, string> = {
  inbox: "Inbox",
  starred: "Starred",
  sent: "Sent",
  archive: "Archive",
  spam: "Spam",
  trash: "Trash",
};

export function folderLabel(folder: ThreadFolder): string {
  return folderLabels[folder];
}

export function isThreadFolder(value: string | null): value is ThreadFolder {
  return threadFolders.some((folder) => folder === value);
}

export function scopeName(mailbox: Mailbox | null): string {
  return mailbox === null ? "All inboxes" : mailboxTitle(mailbox);
}

export function scopeTitle(mailbox: Mailbox | null, folder: ThreadFolder): string {
  return folder === "inbox" ? scopeName(mailbox) : folderLabel(folder);
}

const undoTargets: Record<ThreadFolder, MoveTarget | null> = {
  inbox: "inbox",
  starred: "inbox",
  sent: null,
  archive: "archive",
  spam: "spam",
  trash: "trash",
};

export function undoTarget(folder: ThreadFolder): MoveTarget | null {
  return undoTargets[folder];
}

export function draftsPath(mailboxId: string | null): string {
  return mailboxId === null
    ? "/drafts"
    : `/drafts?${new URLSearchParams({ mailbox: mailboxId }).toString()}`;
}

export function composePath(mailboxId: string | null): string {
  return mailboxId === null
    ? "/compose/new"
    : `/compose/new?${new URLSearchParams({ mailbox: mailboxId }).toString()}`;
}

export type ReplyMode = "reply" | "reply_all" | "forward";

export function replyPath(mode: ReplyMode, messageId: string): string {
  return `/compose/new?${new URLSearchParams({ mode, messageId }).toString()}`;
}

export function threadPath(threadId: string): string {
  return `/threads/${threadId}`;
}

export function attachmentHref(messageId: string, attachmentId: string): string {
  return `/api/messages/${messageId}/attachments/${attachmentId}`;
}

export function attachmentPreviewHref(messageId: string, attachmentId: string): string {
  return `${attachmentHref(messageId, attachmentId)}?inline=1`;
}
