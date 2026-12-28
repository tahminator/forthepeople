import { Button } from "@forthepeople/ui/components/ui/button";

import { SignInCard } from "@/components/sign-in-card";

interface SignInToConnectProps {
  requestId: string;
  error: string | undefined;
}

export function SignInToConnect({ requestId, error }: SignInToConnectProps) {
  return (
    <SignInCard tagline="Sign in to connect an app to your account." error={error}>
      <Button size="lg" asChild>
        <a href={`/auth/google/login?connect=${encodeURIComponent(requestId)}`}>
          {error === undefined ? "Sign in with Google" : "Try another Google account"}
        </a>
      </Button>
    </SignInCard>
  );
}
