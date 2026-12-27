import { KeyRoundIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { Button } from "@forthepeople/ui/components/ui/button";

import { CredentialsDialog } from "@/app/_components/credentials/credentials-dialog";

export function NoCredentials() {
  return (
    <EmptyState
      icon={<KeyRoundIcon />}
      title="No school login saved"
      description="Save your school email, password and authenticator key so your AI assistant can sign in for you."
      action={
        <CredentialsDialog
          trigger={<Button>Add school login</Button>}
          title="Add school login"
          description="All three are needed. Your password and authenticator key are encrypted and never shown here."
        />
      }
    />
  );
}
