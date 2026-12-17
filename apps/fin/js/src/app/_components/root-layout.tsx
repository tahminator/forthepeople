import { PlatformRoot } from "@forthepeople/platform/components/platform-root";

import { appConfig } from "@/app-config";

export function RootLayout() {
  return <PlatformRoot config={appConfig} restoreScroll />;
}
