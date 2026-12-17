import type { ReactNode } from "react";

import { ListRow } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

interface FormRowProps {
  icon?: ReactNode;
  label: ReactNode;
  htmlFor?: string;
  className?: string;
  children?: ReactNode;
}

export function FormRow({ icon, label, htmlFor, className, children }: FormRowProps) {
  return (
    <ListRow className={cn("min-h-12 py-1.5 not-first:before:left-12", className)}>
      {icon === undefined ? null : (
        <span className="flex w-5 shrink-0 justify-center text-muted-foreground [&_svg]:size-5">
          {icon}
        </span>
      )}
      <label htmlFor={htmlFor} className="flex-1 shrink-0 type-body whitespace-nowrap">
        {label}
      </label>
      {children}
    </ListRow>
  );
}

export const inlineInputClass =
  "h-8 min-w-0 rounded-lg bg-fill px-2 type-subheadline text-foreground tabular-nums outline-none focus-visible:ring-4 focus-visible:ring-ring/35 [&::-webkit-calendar-picker-indicator]:hidden";
