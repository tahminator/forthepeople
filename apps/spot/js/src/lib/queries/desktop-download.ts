import { useQuery } from "@tanstack/react-query";

import { detectDesktopSystem, runsDesktopApp } from "@/lib/desktop-download";
import type { DesktopSystem } from "@/lib/desktop-download";

const system = detectDesktopSystem();

export function useDesktopDownload(): DesktopSystem | null {
  const supported = useQuery({
    queryKey: ["desktop-download", system],
    queryFn: () => system !== null && runsDesktopApp(system),
    enabled: system !== null,
    networkMode: "always",
    staleTime: Infinity,
  });

  return supported.data === false ? null : system;
}
