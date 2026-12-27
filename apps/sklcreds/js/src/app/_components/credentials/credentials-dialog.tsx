import type { ReactNode } from "react";
import { toast } from "sonner";

import { FormDialog } from "@forthepeople/ui/components/form-dialog";

import { CredentialsForm } from "@/app/_components/credentials/credentials-form";

interface CredentialsDialogProps {
  trigger: ReactNode;
  title: string;
  description: string;
  email?: string;
}

export function CredentialsDialog({ trigger, title, description, email }: CredentialsDialogProps) {
  return (
    <FormDialog trigger={trigger} title={title} description={description}>
      {(close) => (
        <CredentialsForm
          {...(email === undefined ? {} : { email })}
          onSaved={() => {
            close();
            toast.success("School login saved");
          }}
        />
      )}
    </FormDialog>
  );
}
