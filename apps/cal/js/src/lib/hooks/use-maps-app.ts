import { useSyncExternalStore } from "react";

import { getMapsApp, subscribeMapsApp } from "@/lib/maps";
import type { MapsApp } from "@/lib/maps";

export function useMapsApp(): MapsApp | null {
  return useSyncExternalStore(subscribeMapsApp, getMapsApp);
}
