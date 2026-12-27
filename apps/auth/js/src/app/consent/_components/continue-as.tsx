import { ActivityIndicator } from "@forthepeople/ui/components/activity-indicator";
import { ErrorState } from "@forthepeople/ui/components/error-state";

import { SignInCard } from "@/components/sign-in-card";
import { useAutoContinue } from "@/lib/hooks/use-auto-continue";

interface ContinueAsProps {
  requestId: string;
  app: string;
  email: string;
}

export function ContinueAs({ requestId, app, email }: ContinueAsProps) {
  const proceed = useAutoContinue(requestId);

  if (proceed.isError) {
    return (
      <SignInCard tagline={`Signing you in to ${app} as ${email}.`}>
        <ErrorState
          title={`Couldn’t sign you in to ${app}`}
          error={proceed.error}
          onRetry={() => proceed.mutateAsync({ params: { path: { requestId } } })}
        />
      </SignInCard>
    );
  }

  return (
    <SignInCard tagline={`Signing you in to ${app} as ${email}.`}>
      <output className="flex items-center justify-center gap-2 type-subheadline text-muted-foreground">
        <ActivityIndicator />
        Continuing to {app}
      </output>
    </SignInCard>
  );
}
