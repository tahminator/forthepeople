import { PenLineIcon } from "lucide-react";

import { useSettingsItems } from "@forthepeople/platform/components/settings/settings-items";
import { SettingsLayout } from "@forthepeople/platform/components/settings/settings-layout";
import { SettingsLinkRow } from "@forthepeople/platform/components/settings/settings-link-row";

import { useCalSettingsItem } from "@/app/settings/_components/cal-settings-row";
import { MailboxSection } from "@/app/settings/_components/mailbox-section";
import { useMailboxes } from "@/lib/queries/mailboxes";

const mailboxBaseTerms = [
  "mailbox",
  "mailboxes",
  "inbox",
  "email",
  "google",
  "imap",
  "smtp",
  "reconnect",
  "sync",
  "add",
];

const signatureTerms = [
  "signatures",
  "signature",
  "sign",
  "footer",
  "compose",
  "greetings",
  "greeting",
  "hello",
  "salutation",
];

export function SettingsPage() {
  const settings = useSettingsItems();
  const calItem = useCalSettingsItem();
  const mailboxes = useMailboxes();
  const mailboxTerms = (mailboxes.data?.items ?? []).flatMap((mailbox) => [
    mailbox.email,
    mailbox.displayName ?? "",
  ]);

  return (
    <SettingsLayout
      homeLabel="Inbox"
      suggestion="Try mailboxes, notifications, theme, storage, or account."
      groups={[
        {
          key: "mailboxes",
          terms: [...mailboxBaseTerms, ...mailboxTerms],
          section: <MailboxSection />,
        },
        settings.preferences([
          settings.notifications,
          settings.appearance,
          {
            key: "signatures",
            terms: signatureTerms,
            row: (
              <SettingsLinkRow
                to="/settings/signatures"
                icon={<PenLineIcon />}
                iconClassName="bg-chart-2/15 text-chart-2"
                title="Greetings & Signatures"
                subtitle="Per-mailbox greetings and signatures"
              />
            ),
          },
          settings.storage("On-device mail cache"),
        ]),
        settings.workspace([settings.mcp, calItem, settings.admin]),
        settings.account,
      ]}
    />
  );
}
