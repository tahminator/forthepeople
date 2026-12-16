import { useLocation } from "react-router";

import { isTimeGridPath, viewForPath } from "@/lib/calendar-views";
import { useBackgroundOutlet } from "@/lib/hooks/use-background-outlet";
import { useScrollReset } from "@/lib/hooks/use-scroll-reset";

function isOverlay(pathname: string): boolean {
  return (
    pathname === "/settings" ||
    pathname.startsWith("/settings/") ||
    pathname.startsWith("/events/") ||
    pathname === "/search" ||
    pathname.startsWith("/compose/") ||
    pathname === "/drafts"
  );
}

export function useShellLocation() {
  const { background, overlay } = useBackgroundOutlet(isOverlay);
  const location = useLocation();
  const backgroundPath = background?.context.location.pathname ?? location.pathname;
  const fullBleed = isTimeGridPath(backgroundPath);

  useScrollReset(backgroundPath, !fullBleed);

  return { background, overlay, fullBleed, view: viewForPath(backgroundPath) };
}
