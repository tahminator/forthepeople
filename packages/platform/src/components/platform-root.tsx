import { Outlet, ScrollRestoration, useMatch } from "react-router";

import { InstallGuide } from "@forthepeople/platform/components/install/install-guide";
import { UpdatePrompt } from "@forthepeople/platform/components/update-prompt";
import { AppConfigContext } from "@forthepeople/platform/lib/app-config";
import type { AppConfig } from "@forthepeople/platform/lib/app-config";
import { detectPlatform, isDesktopPlatform } from "@forthepeople/platform/lib/pwa/platform";
import { TextSizeProvider } from "@forthepeople/ui/components/text-size-provider";
import { ThemeProvider, useTheme } from "@forthepeople/ui/components/theme-provider";
import { Toaster } from "@forthepeople/ui/components/ui/sonner";
import { useExternalLinks } from "@forthepeople/ui/lib/hooks/use-external-links";
import { useIsStandalone } from "@forthepeople/ui/lib/hooks/use-is-standalone";

declare global {
  interface ImportMetaEnv {
    readonly VITE_SKIP_INSTALL_GATE?: string;
  }
}

const installGateDisabled = import.meta.env.VITE_SKIP_INSTALL_GATE === "true";
const platform = detectPlatform(navigator.userAgent, navigator.maxTouchPoints);
const desktopBrowser = isDesktopPlatform(platform);

function ThemedToaster() {
  const { resolved } = useTheme();

  return <Toaster theme={resolved} position="top-center" />;
}

interface PlatformRootProps {
  config: AppConfig;
  restoreScroll?: boolean;
}

export function PlatformRoot({ config, restoreScroll = false }: PlatformRootProps) {
  const standalone = useIsStandalone();
  const consent = useMatch("/consent") !== null;

  useExternalLinks();

  return (
    <AppConfigContext.Provider value={config}>
      <ThemeProvider storageKey={`${config.name}-theme`}>
        <TextSizeProvider storageKey={`${config.name}-text-size`}>
          {standalone || consent || desktopBrowser || installGateDisabled ? (
            <Outlet />
          ) : (
            <InstallGuide />
          )}
          {restoreScroll ? <ScrollRestoration /> : null}
          <UpdatePrompt />
          <ThemedToaster />
        </TextSizeProvider>
      </ThemeProvider>
    </AppConfigContext.Provider>
  );
}
