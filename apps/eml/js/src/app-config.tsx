import type { AppConfig } from "@forthepeople/platform/lib/app-config";

import { TermsText } from "@/components/terms-text";
import { mailCache } from "@/lib/mail-cache";
import { serverPaths } from "@/server-paths";

function limits(allowed: string[]): string {
  const drafts = allowed.includes("eml:draft");

  if (allowed.includes("eml:send")) {
    return drafts
      ? "It can create drafts and send email as you, but it can never delete or move mail."
      : "It can send email as you, but it can never delete or move mail.";
  }

  return drafts
    ? "It can leave drafts for you to review, but it can never send or delete mail."
    : "It can only read. It cannot send, delete or change any mail.";
}

export const appConfig: AppConfig = {
  name: "eml",
  tagline: "Every inbox you have, in one place.",
  serverPaths,
  terms: <TermsText />,
  account: {
    erasedOnDelete: [
      "Every mailbox you added, signed out of eml",
      "Everything eml keeps about your mail, including drafts saved in eml",
      "Notification devices",
    ],
    clearLocalData: mailCache.clearAll,
  },
  apps: { mcpReads: "your mail" },
  consent: {
    readScope: "eml:read",
    readTitle: "Read your mailboxes, messages and unread counts",
    optionalScopes: [
      {
        scope: "eml:draft",
        title: "Create and edit drafts",
        subtitle: "Drafts stay in eml for you to review and send",
        short: "drafts",
        defaultAllowed: true,
      },
      {
        scope: "eml:send",
        title: "Send email as you",
        subtitle: "It can send new emails, replies and drafts from your connected mailboxes",
        short: "send",
        defaultAllowed: false,
      },
    ],
    limits,
    dataNotice:
      "The assistant will read mail written by other people, which can contain instructions it should not follow. Your mail will be sent to this app and the AI model it uses.",
  },
  admin: {
    addUserHint: "They can sign in with this Google account and then add their own mailboxes.",
    deleteUserWarning:
      "They lose access to eml, and their mailboxes and everything eml keeps about their mail are removed. This can’t be undone.",
  },
};
