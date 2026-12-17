import { Button } from "@forthepeople/ui/components/ui/button";

import { AddressRow } from "@/app/settings/mailboxes/_components/address-row";
import { googleAddHref } from "@/lib/mailbox-links";

interface GoogleStepProps {
  email: string;
  providerName: string | null;
  onReset: () => void;
}

export function GoogleStep({ email, providerName, onReset }: GoogleStepProps) {
  return (
    <div className="flex flex-col gap-6">
      <AddressRow email={email} provider={providerName ?? "Google"} />
      <div className="flex flex-col gap-2 px-4 type-subheadline text-muted-foreground">
        <p>
          Google shows an “unverified app” screen once because eml is a private app. Choose Continue
          to go past it.
        </p>
        <p>Then tick every Gmail permission so eml can read, send and draft your mail.</p>
      </div>
      <div className="flex flex-col gap-2">
        <Button asChild size="lg" className="w-full">
          <a href={googleAddHref(email)}>Continue with Google</a>
        </Button>
        <Button variant="ghost" size="lg" className="w-full" onClick={onReset}>
          Use a different address
        </Button>
      </div>
    </div>
  );
}
