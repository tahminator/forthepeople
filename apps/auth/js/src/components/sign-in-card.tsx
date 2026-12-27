import type { ReactNode } from "react";

import { Alert, AlertDescription, AlertTitle } from "@forthepeople/ui/components/ui/alert";

interface SignInCardProps {
  tagline: string;
  error?: string | undefined;
  children: ReactNode;
}

export function SignInCard({ tagline, error, children }: SignInCardProps) {
  return (
    <main className="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-10 px-6 pt-[env(safe-area-inset-top)] pb-[calc(env(safe-area-inset-bottom)+1.5rem)]">
      <div className="flex flex-col items-center gap-4 text-center">
        <h1>
          <img
            src="/logo.svg"
            alt="auth"
            width={96}
            height={96}
            className="size-24 rounded-[22%] shadow-[0_8px_24px_rgba(0,0,0,0.12)]"
          />
        </h1>
        <p className="type-body text-muted-foreground">{tagline}</p>
      </div>

      <div className="flex flex-col gap-4">
        {error === undefined ? null : (
          <Alert variant="destructive">
            <AlertTitle>Can’t sign in</AlertTitle>
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        {children}
      </div>
    </main>
  );
}
