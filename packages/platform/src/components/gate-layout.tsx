import type { ReactNode } from "react";

import { SignOutButton } from "@forthepeople/platform/components/account/sign-out-button";
import { PageHeader } from "@forthepeople/ui/components/page-header";
import { ThemeToggle } from "@forthepeople/ui/components/theme-provider";

interface GateLayoutProps {
  title: string;
  intro: ReactNode;
  children: ReactNode;
}

export function GateLayout({ title, intro, children }: GateLayoutProps) {
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="pt-[env(safe-area-inset-top)]">
        <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-end px-4">
          <div className="flex items-center rounded-full glass-sm">
            <ThemeToggle />
            <SignOutButton />
          </div>
        </div>
      </header>
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+2rem)]">
        <PageHeader title={title} />
        <p className="px-1 type-body text-muted-foreground">{intro}</p>
        {children}
      </main>
    </div>
  );
}
