import { SignInCard } from "@/components/sign-in-card";

export function ExpiredRequest() {
  return (
    <SignInCard
      tagline="This sign-in link has expired."
      error="Go back to the app and tap Sign in again."
    >
      {null}
    </SignInCard>
  );
}
