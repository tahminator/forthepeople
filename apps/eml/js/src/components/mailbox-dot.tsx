import { cn } from "@forthepeople/ui/lib/utils";

import { mailboxColorClass } from "@/lib/mailbox-colors";
import type { MailboxColor } from "@/lib/types/api";

interface MailboxDotProps {
  color: MailboxColor;
  className?: string;
}

export function MailboxDot({ color, className }: MailboxDotProps) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "inline-block size-3 shrink-0 rounded-full",
        mailboxColorClass[color],
        className,
      )}
    />
  );
}
