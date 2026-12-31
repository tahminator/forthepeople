import { Navigate } from "react-router";

import { FormError } from "@forthepeople/ui/components/form-error";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import {
  useCancelDesktopSignIn,
  useDesktopSignIn,
  useStartDesktopSignIn,
} from "@/lib/queries/desktop-sign-in";
import type { DesktopSignInState } from "@/lib/queries/desktop-sign-in";

const errorMessages: Record<NonNullable<DesktopSignInState["error"]>, string> = {
  not_allowed: "This Google account is not on the allow-list.",
  failed: "Sign-in failed. Please try again.",
  expired: "Sign-in took too long. Please try again.",
};

function Waiting() {
  const cancel = useCancelDesktopSignIn();

  return (
    <div className="flex flex-col gap-4 text-center">
      <p className="type-body text-muted-foreground">
        Finish signing in to Google in your browser, then come back here.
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

function SignIn({ reason }: { reason: DesktopSignInState["error"] }) {
  const start = useStartDesktopSignIn();
  const error = start.error ?? (reason === undefined ? null : new Error(errorMessages[reason]));

  return (
    <div className="flex flex-col gap-4">
      {error === null ? null : <FormError title="Can’t sign in" error={error} />}
      <Button
        size="lg"
        disabled={start.isPending}
        onClick={() => {
          start.mutate();
        }}
      >
        Sign in with Google
      </Button>
    </div>
  );
}

export function DesktopSignIn() {
  const signIn = useDesktopSignIn();

  return (
    <QueryContent query={signIn} skeleton={<Skeleton className="h-11 w-full rounded-2xl" />}>
      {({ status, error }) => {
        if (status === "signed_in") {
          return <Navigate to="/" replace />;
        }

        return status === "waiting" ? <Waiting /> : <SignIn reason={error} />;
      }}
    </QueryContent>
  );
}
