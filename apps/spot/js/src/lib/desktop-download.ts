import { detectPlatform, isDesktopPlatform } from "@forthepeople/platform/lib/pwa/platform";

import { isDesktopApp } from "@/lib/desktop";

export const desktopDownloadUrl = "https://github.com/tahminator/forthepeople/releases/latest";

export type DesktopSystem = "Mac" | "Windows";

interface Processor {
  architecture?: string;
  bitness?: string;
}

declare global {
  interface Navigator {
    readonly userAgentData?: {
      getHighEntropyValues: (hints: (keyof Processor)[]) => Promise<Processor>;
    };
  }
}

export function detectDesktopSystem(): DesktopSystem | null {
  const { userAgent, maxTouchPoints } = navigator;

  if (isDesktopApp || !isDesktopPlatform(detectPlatform(userAgent, maxTouchPoints))) {
    return null;
  }

  if (userAgent.includes("Macintosh")) {
    return "Mac";
  }

  return userAgent.includes("Windows NT") ? "Windows" : null;
}

export async function runsDesktopApp(system: DesktopSystem): Promise<boolean> {
  const processor = await navigator.userAgentData?.getHighEntropyValues([
    "architecture",
    "bitness",
  ]);

  return system === "Mac" ? processor?.architecture !== "x86" : processor?.bitness !== "32";
}
