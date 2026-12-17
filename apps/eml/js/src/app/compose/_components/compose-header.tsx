import type { ReactNode } from "react";

interface ComposeHeaderProps {
  leading: ReactNode;
  status?: ReactNode;
  trailing?: ReactNode;
}

export function ComposeHeader({ leading, status, trailing }: ComposeHeaderProps) {
  return (
    <header className="sticky top-0 z-10 pt-[env(safe-area-inset-top)]">
      <div className="mx-auto grid h-13.5 max-w-2xl grid-cols-[1fr_auto_1fr] items-center gap-2 px-4">
        <div className="flex justify-start">{leading}</div>
        <output className="type-footnote text-muted-foreground">{status}</output>
        <div className="flex justify-end">{trailing}</div>
      </div>
    </header>
  );
}
