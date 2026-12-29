import { ChevronDownIcon } from "lucide-react";

import { cn } from "@forthepeople/ui/lib/utils";

import { accountColorClass } from "@/lib/account-colors";
import type { AccountColor } from "@/lib/types/calendar";

interface ScopeButtonProps {
  label: string;
  color: AccountColor | undefined;
  onClick: () => void;
}

export function ScopeButton({ label, color, onClick }: ScopeButtonProps) {
  return (
    <button
      type="button"
      aria-label={`${label}, choose calendars`}
      onClick={onClick}
      className="-mx-1 flex max-w-full items-center gap-1.5 rounded-full px-1 type-subheadline text-muted-foreground outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-60"
    >
      {color === undefined ? null : (
        <span
          aria-hidden="true"
          className={cn("size-2 shrink-0 rounded-full", accountColorClass[color])}
        />
      )}
      <span className="truncate">{label}</span>
      <ChevronDownIcon aria-hidden="true" className="size-3.5 shrink-0" />
    </button>
  );
}
