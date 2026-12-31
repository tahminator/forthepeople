import { ChevronDownIcon } from "lucide-react";
import type { ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { SheetGrabber } from "@/components/sheet-grabber";
import type { DragSheet as DragSheetState } from "@/lib/hooks/use-drag-sheet";
import { useSheetFocus } from "@/lib/hooks/use-sheet-focus";

interface DragSheetProps {
  sheet: DragSheetState;
  label: string;
  closeLabel: string;
  trailing?: ReactNode;
  className?: string;
  headerClassName?: string;
  children: ReactNode;
}

export function DragSheet({
  sheet,
  label,
  closeLabel,
  trailing,
  className,
  headerClassName,
  children,
}: DragSheetProps) {
  const { sheetRef, mounted, close } = sheet;

  useSheetFocus(sheet);

  if (!mounted) {
    return null;
  }

  return (
    <section
      ref={sheetRef}
      aria-label={label}
      tabIndex={-1}
      data-scroll-lock=""
      className={cn(
        "fixed inset-0 z-40 flex flex-col overflow-y-auto overscroll-contain rounded-t-[26px] bg-background shadow-[0_-8px_48px_rgba(0,0,0,0.22)] will-change-transform outline-none",
        className,
      )}
    >
      <header
        className={cn(
          "sticky top-0 z-10 shrink-0 touch-none pt-(--safe-area-top)",
          headerClassName,
        )}
      >
        <SheetGrabber className="top-[calc(var(--safe-area-top)+0.375rem)]" />
        <div className="mx-auto flex h-16 max-w-2xl items-end justify-between gap-3 px-4 pb-1">
          <Button
            variant="ghost"
            size="icon-lg"
            className="rounded-full glass-sm text-foreground"
            aria-label={closeLabel}
            onClick={close}
          >
            <ChevronDownIcon className="size-6" />
          </Button>
          {trailing}
        </div>
      </header>
      <div className="mx-auto flex w-full max-w-2xl flex-[1_0_auto] flex-col gap-6 px-4 pt-1 pb-[max(env(safe-area-inset-bottom),1rem)]">
        {children}
      </div>
    </section>
  );
}
