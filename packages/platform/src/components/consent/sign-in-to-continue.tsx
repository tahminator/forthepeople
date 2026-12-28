import { ConsentFrame } from "@forthepeople/platform/components/consent/consent-frame";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { Alert, AlertDescription, AlertTitle } from "@forthepeople/ui/components/ui/alert";
import { Button } from "@forthepeople/ui/components/ui/button";

export type LoginError = "not_allowed" | "failed";

function loginErrorMessage(error: LoginError, name: string): string {
  return error === "not_allowed"
    ? `This Google account doesn’t have access to ${name}, so it can’t connect apps to it.`
    : "Sign-in failed. Please try again.";
}

interface SignInToContinueProps {
  request: string;
  error: LoginError | null;
}

export function SignInToContinue({ request, error }: SignInToContinueProps) {
  const { name } = useAppConfig();

  return (
    <ConsentFrame
      title="Sign in to continue"
      subtitle={`An app wants to connect to your ${name} account.`}
    >
      {error === null ? null : (
        <Alert variant="destructive">
          <AlertTitle>Can’t sign in</AlertTitle>
          <AlertDescription>{loginErrorMessage(error, name)}</AlertDescription>
        </Alert>
      )}
      <Button size="lg" asChild>
        <a href={`/auth/google/login?consent=${encodeURIComponent(request)}`}>
          Sign in with Google
        </a>
      </Button>
    </ConsentFrame>
  );
}
