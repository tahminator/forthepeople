import { ChevronDownIcon } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";

import { MapsButton } from "@/components/maps-button";
import { MapsMenu } from "@/components/maps-menu";
import { mapsApps } from "@/lib/maps";
import type { MapsApp } from "@/lib/maps";

interface MapsSplitButtonProps {
  label: string;
  menuLabel: string;
  variant?: NonNullable<ComponentProps<typeof Button>["variant"]>;
  href: (app: MapsApp) => string;
  children: ReactNode;
}

export function MapsSplitButton({
  label,
  menuLabel,
  variant = "default",
  href,
  children,
}: MapsSplitButtonProps) {
  if (mapsApps.length === 1) {
    return (
      <MapsButton
        variant={variant}
        aria-label={label}
        className="rounded-full type-subheadline"
        href={href}
      >
        {children}
      </MapsButton>
    );
  }

  return (
    <div className="flex gap-px">
      <MapsButton
        variant={variant}
        aria-label={label}
        className="rounded-l-full rounded-r-none pr-2.5 pl-3.5 type-subheadline"
        href={href}
      >
        {children}
      </MapsButton>
      <MapsMenu href={href}>
        <Button
          type="button"
          variant={variant}
          aria-label={menuLabel}
          className="w-8 rounded-l-none rounded-r-full pr-1 pl-0"
        >
          <ChevronDownIcon aria-hidden="true" />
        </Button>
      </MapsMenu>
    </div>
  );
}
