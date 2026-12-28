import { CheckIcon } from "lucide-react";
import { useState } from "react";
import type { ReactNode } from "react";

import { Popover, PopoverContent, PopoverTrigger } from "@forthepeople/ui/components/ui/popover";

import { useMapsApp } from "@/lib/hooks/use-maps-app";
import { mapsAppLabels, mapsApps, openMaps, saveMapsApp } from "@/lib/maps";
import type { MapsApp } from "@/lib/maps";

interface MapsMenuProps {
  href: (app: MapsApp) => string;
  children: ReactNode;
}

export function MapsMenu({ href, children }: MapsMenuProps) {
  const app = useMapsApp();
  const [open, setOpen] = useState(false);

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>{children}</PopoverTrigger>
      <PopoverContent align="start" collisionPadding={16} className="w-64 gap-0 p-1">
        <p className="px-3 pt-2 pb-1 type-footnote text-muted-foreground">
          {app === null ? "Open places in" : "Open this time in"}
        </p>
        {mapsApps.map((choice) => (
          <button
            key={choice}
            type="button"
            className="flex min-h-11 w-full items-center gap-3 rounded-2xl px-3 text-left type-body outline-none focus-visible:bg-accent active:bg-accent"
            onClick={() => {
              setOpen(false);

              if (app === null) {
                saveMapsApp(choice);
              }

              openMaps(href(choice));
            }}
          >
            {mapsAppLabels[choice]}
            {choice === app ? (
              <CheckIcon aria-label="Default" className="ml-auto size-4 text-muted-foreground" />
            ) : null}
          </button>
        ))}
        <p className="px-3 pt-1 pb-2 type-caption1 text-muted-foreground">
          {app === null
            ? "Change this later in Settings, Places."
            : "Change the default in Settings, Places."}
        </p>
      </PopoverContent>
    </Popover>
  );
}
