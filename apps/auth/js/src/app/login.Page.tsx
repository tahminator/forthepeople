import { useSearchParams } from "react-router";

import { Button } from "@forthepeople/ui/components/ui/button";

import { SignInCard } from "@/components/sign-in-card";
import { loginErrorMessage } from "@/lib/login-error";

export function LoginPage() {
  const [searchParams] = useSearchParams();

  return (
    <SignInCard
      tagline="One sign-in for every app, and who can use which."
      error={loginErrorMessage(searchParams.get("error"))}
    >
      <Button size="lg" asChild>
        <a href="/auth/google/login">Sign in with Google</a>
      </Button>
    </SignInCard>
  );
}
