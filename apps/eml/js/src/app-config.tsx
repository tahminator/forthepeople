import type { AppConfig } from "@forthepeople/platform/lib/app-config";

import { TermsText } from "@/components/terms-text";
import { clearLocalData } from "@/lib/mail-cache";
import { serverPaths } from "@/server-paths";

function never(send: boolean, organize: boolean): string {
  if (send) {
    return organize ? "delete mail forever" : "move or delete mail";
  }

  return organize ? "send mail or delete it forever" : "send, move or delete mail";
}

function limits(allowed: string[]): string {
  const drafts = allowed.includes("eml:draft");
  const send = allowed.includes("eml:send");
  const organize = allowed.includes("eml:organize");

  const can = [
    drafts ? "leave drafts for you to review" : null,
    send ? "send email as you" : null,
    organize ? "archive, trash, star and mark your mail" : null,
  ].filter((phrase) => phrase !== null);

  if (can.length === 0) {
    return "It can only read. It cannot send, delete or change any mail.";
  }

  const last = can.pop() ?? "";
  const capabilities = can.length === 0 ? last : `${can.join(", ")} and ${last}`;

  return `It can ${capabilities}, but it can never ${never(send, organize)}.`;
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
    clearLocalData,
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
      {
        scope: "eml:organize",
        title: "Organize your mail",
        subtitle:
          "It can archive, trash, star and mark threads read or unread. Nothing is deleted forever",
        short: "organize",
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
