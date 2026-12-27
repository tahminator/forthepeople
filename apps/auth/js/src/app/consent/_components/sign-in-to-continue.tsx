import { Button } from "@forthepeople/ui/components/ui/button";

import { SignInCard } from "@/components/sign-in-card";

interface SignInToContinueProps {
  requestId: string;
  app: { app: string; url: string };
  error: string | undefined;
}

export function SignInToContinue({ requestId, app, error }: SignInToContinueProps) {
  return (
    <SignInCard tagline={`Sign in to continue to ${app.app}.`} error={error}>
      <Button size="lg" asChild>
        <a href={`/auth/google/login?consent=${encodeURIComponent(requestId)}`}>
          {error === undefined ? "Sign in with Google" : "Try another Google account"}
        </a>
      </Button>
      {error === undefined ? null : (
        <Button size="lg" variant="outline" asChild>
          <a href={app.url}>Back to {app.app}</a>
        </Button>
      )}
    </SignInCard>
  );
}
