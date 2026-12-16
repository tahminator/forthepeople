import { ChevronRightIcon } from "lucide-react";
import type { ReactNode } from "react";
import { Link } from "react-router";

import { ListRow, ListRowLabel } from "@/components/list-section";
import { cn } from "@/lib/utils";

interface SettingsLinkRowProps {
  to: string;
  icon: ReactNode;
  title: string;
  subtitle?: string | undefined;
  value?: string | undefined;
  iconClassName?: string | undefined;
}

export function SettingsLinkRow({
  to,
  icon,
  title,
  subtitle,
  value,
  iconClassName,
}: SettingsLinkRowProps) {
  return (
    <ListRow className="p-0 not-first:before:left-17">
      <Link
        to={to}
        preventScrollReset
        className="flex min-h-13 w-full items-center gap-3 px-4 py-2 outline-none focus-visible:bg-fill active:bg-fill"
      >
        <span
          className={cn(
            "flex size-10 shrink-0 items-center justify-center rounded-xl bg-primary/15 text-primary [&_svg]:size-5",
            iconClassName,
          )}
        >
          {icon}
        </span>
        <ListRowLabel title={title} subtitle={subtitle} />
        {value === undefined || value === "" ? null : (
          <span className="max-w-36 shrink-0 truncate type-subheadline text-muted-foreground">
            {value}
          </span>
        )}
        <ChevronRightIcon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
      </Link>
    </ListRow>
  );
}
