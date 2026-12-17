import type { AppConfig } from "@forthepeople/platform/lib/app-config";

import { TermsText } from "@/components/terms-text";
import { clearLocalData } from "@/lib/event-cache";
import { serverPaths } from "@/server-paths";

function limits(allowed: string[]): string {
  const drafts = allowed.includes("cal:draft");

  if (allowed.includes("cal:write")) {
    return drafts
      ? "It can create drafts and edit or answer events as you, but it can never delete events."
      : "It can create, update and answer events as you, but it can never delete events.";
  }

  return drafts
    ? "It can leave drafts for you to review, but it can never save or delete events."
    : "It can only read. It cannot create, edit, answer or delete any events.";
}

export const appConfig: AppConfig = {
  name: "cal",
  tagline: "Every calendar you have, in one place.",
  serverPaths,
  terms: <TermsText />,
  account: {
    erasedOnDelete: [
      "Every Google account you added, signed out of cal",
      "Everything cal keeps about your calendars, including event drafts saved in cal",
      "Notification devices",
    ],
    clearLocalData,
  },
  apps: { mcpReads: "your calendars" },
  consent: {
    readScope: "cal:read",
    readTitle: "Read your calendars, events and search results",
    optionalScopes: [
      {
        scope: "cal:draft",
        title: "Create and edit event drafts",
        subtitle: "Drafts stay in cal for you to review and save",
        short: "drafts",
        defaultAllowed: true,
      },
      {
        scope: "cal:write",
        title: "Create and update events",
        subtitle: "It can add events, change them, and answer invitations on your behalf",
        short: "write",
        defaultAllowed: false,
      },
    ],
    exclusiveScope: {
      scope: "cal:embed",
      title: "Show live event cards and answer invitations from connected apps",
      summary: "Live event cards",
      limits: "It can embed single events from your invites and submit RSVPs from those cards.",
    },
    limits,
    dataNotice:
      "The assistant will read events written by other people, which can contain instructions it should not follow. Your events will be sent to this app and the AI model it uses.",
  },
  admin: {
    addUserHint: "They can sign in with this Google account and then add their own calendars.",
    deleteUserWarning:
      "They lose access to cal, and their Google accounts and everything cal keeps about their calendars are removed. This can’t be undone.",
  },
};
