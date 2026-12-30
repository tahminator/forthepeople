import type { ReactNode } from "react";

interface SignInLayoutProps {
  tagline: string;
  children: ReactNode;
}

export function SignInLayout({ tagline, children }: SignInLayoutProps) {
  return (
    <main className="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-8 px-6 py-8">
      <div className="flex flex-col items-center gap-4 text-center">
        <h1>
          <img
            src="/logo.svg"
            alt="spot"
            width={96}
            height={96}
            className="size-24 rounded-[22%] shadow-[0_8px_24px_rgba(0,0,0,0.12)]"
          />
        </h1>
        <p className="type-body text-muted-foreground">{tagline}</p>
      </div>
      {children}
    </main>
  );
}
