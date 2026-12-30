import { FormError } from "@forthepeople/ui/components/form-error";
import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { formText } from "@forthepeople/ui/lib/form-data";

import { CopyButton } from "@/app/_components/copy-button";
import { SignInLayout } from "@/app/_components/sign-in-layout";
import type { Session } from "@/lib/api";
import { useSignIn } from "@/lib/queries/session";

export function SignIn({ session }: { session: Session }) {
  const signIn = useSignIn();
  const error = signIn.error ?? (session.error === undefined ? null : new Error(session.error));

  return (
    <SignInLayout tagline="Can your Mac play Spotify in here?">
      <ListSection
        header="Redirect URI"
        footer="Add this to your app in Spotify’s developer dashboard."
      >
        <ListRow className="pr-1">
          <ListRowLabel title={session.redirectUri} />
          <CopyButton
            variant="ghost"
            size="icon-lg"
            aria-label="Copy redirect URI"
            getText={() => session.redirectUri}
            copied="Redirect URI copied"
          />
        </ListRow>
      </ListSection>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          signIn.mutate(formText(new FormData(event.currentTarget), "clientId"));
        }}
      >
        <TextField
          label="Client ID"
          name="clientId"
          defaultValue={session.clientId}
          required
          autoComplete="off"
          autoCapitalize="off"
          autoCorrect="off"
          spellCheck={false}
          hint="From the same app’s settings. You need Spotify Premium."
        />
        {error === null ? null : <FormError title="Couldn’t sign in" error={error} />}
        <Button type="submit" size="lg" disabled={signIn.isPending}>
          {signIn.isPending ? <Spinner /> : null}
          Sign in with Spotify
        </Button>
      </form>
    </SignInLayout>
  );
}
