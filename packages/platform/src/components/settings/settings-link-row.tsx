import type { ReactNode } from "react";

import { ListLinkRow } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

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
    <ListLinkRow
      to={to}
      preventScrollReset
      leading={
        <span
          className={cn(
            "flex size-10 items-center justify-center rounded-xl bg-primary/15 text-primary [&_svg]:size-5",
            iconClassName,
          )}
        >
          {icon}
        </span>
      }
      title={title}
      subtitle={subtitle}
      value={value}
      chevron
    />
  );
}
