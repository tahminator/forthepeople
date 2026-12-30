import { useState } from "react";

import { FormError } from "@forthepeople/ui/components/form-error";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { TextField } from "@forthepeople/ui/components/text-field";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { formText } from "@forthepeople/ui/lib/form-data";

import {
  useCancelDesktopSignIn,
  useDesktopSignIn,
  useStartDesktopSignIn,
} from "@/lib/queries/desktop-sign-in";
import type { DesktopSignIn } from "@/lib/queries/desktop-sign-in";

function Waiting() {
  const cancel = useCancelDesktopSignIn();

  return (
    <div className="flex flex-col gap-4 text-center">
      <p className="type-body text-muted-foreground">
        Finish signing in to Spotify in your browser, then come back here.
      </p>
      <Button
        variant="outline"
        size="lg"
        disabled={cancel.isPending}
        onClick={() => {
          cancel.mutate();
        }}
      >
        Cancel
      </Button>
    </div>
  );
}

interface OwnClientIdProps {
  session: DesktopSignIn;
  pending: boolean;
  onStart: (clientId: string) => void;
}

function OwnClientId({ session, pending, onStart }: OwnClientIdProps) {
  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        onStart(formText(new FormData(event.currentTarget), "clientId"));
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
        hint="From your app in Spotify’s developer dashboard."
      />
      <Button type="submit" variant="outline" size="lg" disabled={pending}>
        Use this Client ID
      </Button>
      <ListSection header="Redirect URI" footer="The same app needs this redirect URI.">
        <ListRow>
          <code className="truncate type-subheadline select-all">{session.redirectUri}</code>
        </ListRow>
      </ListSection>
    </form>
  );
}

function SignIn({ session }: { session: DesktopSignIn }) {
  const start = useStartDesktopSignIn();
  const [ownId, setOwnId] = useState(false);
  const error = start.error ?? (session.error === undefined ? null : new Error(session.error));

  return (
    <div className="flex flex-col gap-4">
      {error === null ? null : <FormError title="Couldn’t connect Spotify" error={error} />}
      <Button
        size="lg"
        disabled={start.isPending}
        onClick={() => {
          start.mutate("");
        }}
      >
        Sign in with Spotify
      </Button>
      {ownId ? (
        <OwnClientId session={session} pending={start.isPending} onStart={start.mutate} />
      ) : (
        <Button
          variant="ghost"
          onClick={() => {
            setOwnId(true);
          }}
        >
          Use your own Client ID
        </Button>
      )}
    </div>
  );
}

export function DesktopConnect() {
  const signIn = useDesktopSignIn();

  return (
    <QueryContent query={signIn} skeleton={<Skeleton className="h-28 w-full rounded-2xl" />}>
      {(session) => (session.status === "signed_out" ? <SignIn session={session} /> : <Waiting />)}
    </QueryContent>
  );
}
