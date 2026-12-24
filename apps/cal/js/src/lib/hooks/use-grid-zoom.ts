import { useSyncExternalStore } from "react";

import { getGridZoom, subscribeGridZoom } from "@/lib/grid-zoom";

export function useGridZoom(): number {
  return useSyncExternalStore(subscribeGridZoom, getGridZoom);
}
