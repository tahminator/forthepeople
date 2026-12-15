import { FormError } from "@/components/form-error";
import { TextField } from "@/components/text-field";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { formText } from "@/lib/form-data";

interface EmailStepProps {
  pending: boolean;
  error: unknown;
  onSubmit: (email: string) => void;
}

export function EmailStep({ pending, error, onSubmit }: EmailStepProps) {
  return (
    <form
      className="flex flex-col gap-6"
      onSubmit={(event) => {
        event.preventDefault();

        onSubmit(formText(new FormData(event.currentTarget), "email"));
      }}
    >
      <TextField
        label="Email address"
        name="email"
        type="email"
        required
        autoComplete="email"
        autoCapitalize="none"
        spellCheck={false}
        enterKeyHint="go"
        placeholder="you@example.com"
        hint="Gmail, Google Workspace, or any address with IMAP."
      />
      {error === null ? null : <FormError title="Couldn’t look up this address" error={error} />}
      <Button type="submit" size="lg" className="w-full" disabled={pending}>
        {pending ? <Spinner /> : null}
        Continue
      </Button>
    </form>
  );
}
