import { useState } from "react";
import type { ComponentProps } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@forthepeople/ui/components/ui/popover";

import { useMapsApp } from "@/lib/hooks/use-maps-app";
import { mapsAppLabels, mapsApps, openMaps, saveMapsApp } from "@/lib/maps";
import type { MapsApp } from "@/lib/maps";

interface MapsButtonProps extends Omit<
  ComponentProps<typeof Button>,
  "asChild" | "onClick" | "type"
> {
  href: (app: MapsApp) => string;
}

export function MapsButton({ href, ...button }: MapsButtonProps) {
  const app = useMapsApp();
  const [choosing, setChoosing] = useState(false);

  if (app !== null) {
    return (
      <Button
        {...button}
        type="button"
        onClick={() => {
          openMaps(href(app));
        }}
      />
    );
  }

  return (
    <Popover open={choosing} onOpenChange={setChoosing}>
      <PopoverTrigger asChild>
        <Button {...button} type="button" />
      </PopoverTrigger>
      <PopoverContent align="start" collisionPadding={16} className="w-64 gap-0 p-1">
        <p className="px-3 pt-2 pb-1 type-footnote text-muted-foreground">Open places in</p>
        {mapsApps.map((choice) => (
          <button
            key={choice}
            type="button"
            className="flex min-h-11 w-full items-center rounded-2xl px-3 text-left type-body outline-none focus-visible:bg-accent active:bg-accent"
            onClick={() => {
              setChoosing(false);
              saveMapsApp(choice);
              openMaps(href(choice));
            }}
          >
            {mapsAppLabels[choice]}
          </button>
        ))}
        <p className="px-3 pt-1 pb-2 type-caption1 text-muted-foreground">
          Change this later in Settings, Places.
        </p>
      </PopoverContent>
    </Popover>
  );
}
