import { ChevronRightIcon, InfoIcon } from "lucide-react";

import { TextField } from "@forthepeople/ui/components/text-field";
import { Alert, AlertDescription } from "@forthepeople/ui/components/ui/alert";

import { ServerFields } from "@/app/settings/mailboxes/_components/server-fields";
import type { MailboxDiscovery } from "@/lib/types/api";

export function AdvancedSettings({ discovery }: { discovery: MailboxDiscovery }) {
  const guessed = discovery.source === "guess";

  return (
    <>
      {guessed ? (
        <Alert className="*:[svg]:text-primary">
          <InfoIcon />
          <AlertDescription className="text-foreground">
            We couldn’t find settings for this domain. Check them with your provider.
          </AlertDescription>
        </Alert>
      ) : null}
      <details open={guessed} className="group rounded-[26px] bg-card">
        <summary className="flex min-h-13 list-none items-center justify-between gap-3 px-4 py-2 type-body [&::-webkit-details-marker]:hidden">
          Advanced
          <ChevronRightIcon
            className="size-4 shrink-0 text-muted-foreground transition-transform group-open:rotate-90"
            aria-hidden="true"
          />
        </summary>
        <div className="flex flex-col gap-6 px-4 pt-2 pb-5">
          <TextField
            label="Username"
            name="username"
            defaultValue={discovery.username}
            autoCapitalize="none"
            autoComplete="username"
            spellCheck={false}
          />
          <ServerFields name="imap" label="Incoming mail (IMAP)" defaults={discovery.imap} />
          <ServerFields name="smtp" label="Outgoing mail (SMTP)" defaults={discovery.smtp} />
        </div>
      </details>
    </>
  );
}
