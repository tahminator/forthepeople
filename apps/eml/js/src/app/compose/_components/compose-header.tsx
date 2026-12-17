import type { ReactNode } from "react";

import { useSheetDismiss } from "@/lib/hooks/use-sheet-dismiss";

interface ComposeHeaderProps {
  leading: ReactNode;
  status?: ReactNode;
  trailing?: ReactNode;
  onDismiss: () => void;
}

export function ComposeHeader({ leading, status, trailing, onDismiss }: ComposeHeaderProps) {
  const dragHandlers = useSheetDismiss(onDismiss);

  return (
    <header
      {...dragHandlers}
      className="sticky top-0 z-10 touch-none rounded-t-[26px] bg-background/85 backdrop-blur-xl select-none"
    >
      <div
        aria-hidden="true"
        className="mx-auto h-1.5 w-9 translate-y-1.5 rounded-full bg-label-tertiary"
      />
      <div className="mx-auto grid h-14 max-w-2xl grid-cols-[1fr_auto_1fr] items-center gap-2 px-4">
        <div className="flex justify-start">{leading}</div>
        <output className="type-footnote text-muted-foreground">{status}</output>
        <div className="flex justify-end">{trailing}</div>
      </div>
    </header>
  );
}
