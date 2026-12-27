import { FormError } from "@forthepeople/ui/components/form-error";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formSecret, formText } from "@forthepeople/ui/lib/form-data";

import { useSaveCredentials } from "@/lib/queries/credentials";

interface CredentialsFormProps {
  email?: string;
  onSaved: () => void;
}

export function CredentialsForm({ email = "", onSaved }: CredentialsFormProps) {
  const save = useSaveCredentials();

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();

        const form = new FormData(event.currentTarget);

        save.mutate(
          {
            body: {
              email: formText(form, "email"),
              password: formSecret(form, "password"),
              authenticator: formText(form, "authenticator"),
            },
          },
          { onSuccess: onSaved },
        );
      }}
    >
      <TextField
        label="School email"
        name="email"
        type="email"
        defaultValue={email}
        required
        autoComplete="off"
        autoCapitalize="off"
        spellCheck={false}
      />
      <TextField label="Password" name="password" type="password" required autoComplete="off" />
      <TextField
        label="Authenticator key"
        name="authenticator"
        required
        autoComplete="off"
        autoCapitalize="off"
        autoCorrect="off"
        spellCheck={false}
        hint="The setup key from your school’s two-step sign-in, or the otpauth:// link inside its QR code."
      />
      {save.isError ? <FormError title="Couldn’t save your login" error={save.error} /> : null}
      <Button type="submit" disabled={save.isPending}>
        {save.isPending ? <Spinner /> : null}
        Save
      </Button>
    </form>
  );
}
