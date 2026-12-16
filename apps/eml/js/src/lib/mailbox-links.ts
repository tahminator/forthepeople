import type { Mailbox } from "@/lib/types/api";

export const addMailboxPath = "/settings/mailboxes/new";

export function mailboxPath(mailboxId: string): string {
  return `/settings/mailboxes/${mailboxId}`;
}

export function googleAddHref(email: string): string {
  return `/mailboxes/google/start?${new URLSearchParams({ email }).toString()}`;
}

export function googleReconnectHref(mailboxId: string): string {
  return `/mailboxes/google/start?${new URLSearchParams({ mailbox: mailboxId }).toString()}`;
}

export function mailboxKindLabel(mailbox: Mailbox): string {
  if (mailbox.kind === "imap") {
    return `IMAP · ${mailbox.imap.host}`;
  }

  return mailbox.hostedDomain === null ? "Google" : `Google Workspace · ${mailbox.hostedDomain}`;
}

export function mailboxTitle(mailbox: Mailbox): string {
  return mailbox.displayName ?? mailbox.email;
}
