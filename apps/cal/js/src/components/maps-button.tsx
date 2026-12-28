import type { ComponentProps } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";

import { MapsMenu } from "@/components/maps-menu";
import { useMapsApp } from "@/lib/hooks/use-maps-app";
import { openMaps } from "@/lib/maps";
import type { MapsApp } from "@/lib/maps";

interface MapsButtonProps extends Omit<
  ComponentProps<typeof Button>,
  "asChild" | "onClick" | "type"
> {
  href: (app: MapsApp) => string;
}

export function MapsButton({ href, ...button }: MapsButtonProps) {
  const app = useMapsApp();

  if (app === null) {
    return (
      <MapsMenu href={href}>
        <Button {...button} type="button" />
      </MapsMenu>
    );
  }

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
