import { CheckIcon, PencilIcon } from "lucide-react";
import type { ReactNode } from "react";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Badge } from "@forthepeople/ui/components/ui/badge";
import { Button } from "@forthepeople/ui/components/ui/button";
import { formatDateTime } from "@forthepeople/ui/lib/format";

import { CredentialsDialog } from "@/app/_components/credentials/credentials-dialog";
import { DeleteCredentialsButton } from "@/app/_components/credentials/delete-credentials-button";
import { TestSection } from "@/app/_components/credentials/test-section";
import type { Authenticator, SavedCredentials as Saved } from "@/lib/types/api";

function DetailRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <ListRow className="justify-between not-first:before:left-4">
      <span className="shrink-0 type-body">{label}</span>
      <span className="flex min-w-0 items-center justify-end gap-2 type-body text-muted-foreground">
        {children}
      </span>
    </ListRow>
  );
}

function SavedBadge() {
  return (
    <Badge variant="secondary">
      <CheckIcon />
      Saved
    </Badge>
  );
}

function authenticatorSummary({ algorithm, digits, period }: Authenticator): string {
  return `${String(digits)} digits · ${String(period)} s · ${algorithm}`;
}

export function SavedCredentials({ credentials }: { credentials: Saved }) {
  return (
    <>
      <ListSection
        header="Saved"
        footer="Your password and authenticator key are encrypted and never shown here."
      >
        <DetailRow label="Email">
          <span className="truncate">{credentials.email}</span>
        </DetailRow>
        <DetailRow label="Password">{credentials.passwordSet ? <SavedBadge /> : null}</DetailRow>
        <DetailRow label="Authenticator">
          {credentials.authenticatorSet ? <SavedBadge /> : null}
        </DetailRow>
        <DetailRow label="Codes">
          <span className="truncate">{authenticatorSummary(credentials.authenticator)}</span>
        </DetailRow>
        <DetailRow label="Updated">{formatDateTime(credentials.updatedAt)}</DetailRow>
      </ListSection>
      <div className="flex gap-3">
        <CredentialsDialog
          trigger={
            <Button variant="secondary" className="flex-1">
              <PencilIcon />
              Replace
            </Button>
          }
          title="Replace school login"
          description="Enter all three again. The saved password and authenticator key are never shown."
          email={credentials.email}
        />
        <DeleteCredentialsButton />
      </div>
      <TestSection key={credentials.updatedAt} />
    </>
  );
}
