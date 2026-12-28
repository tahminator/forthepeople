import { ChevronLeftIcon } from "lucide-react";
import type { ReactNode } from "react";
import { Link } from "react-router";

import { PageHeader } from "@forthepeople/ui/components/page-header";
import { ThemeToggle } from "@forthepeople/ui/components/theme-provider";
import { Button } from "@forthepeople/ui/components/ui/button";

interface ScreenProps {
  title: string;
  back?: { to: string; label: string };
  actions?: ReactNode;
  children: ReactNode;
}

export function Screen({ title, back, actions, children }: ScreenProps) {
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="pt-[env(safe-area-inset-top)]">
        <div className="mx-auto flex h-13.5 max-w-2xl items-center justify-between px-4">
          {back === undefined ? (
            <span />
          ) : (
            <Button variant="ghost" className="-ml-2 px-2 text-primary" asChild>
              <Link to={back.to}>
                <ChevronLeftIcon />
                {back.label}
              </Link>
            </Button>
          )}
          <div className="flex items-center rounded-full glass-sm">
            <ThemeToggle />
          </div>
        </div>
      </header>
      <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col gap-6 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+2rem)]">
        <PageHeader title={title} actions={actions} />
        {children}
      </main>
    </div>
  );
}
