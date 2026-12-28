import { Outlet } from "react-router";

import { TextSizeProvider } from "@forthepeople/ui/components/text-size-provider";
import { ThemeProvider, useTheme } from "@forthepeople/ui/components/theme-provider";
import { Toaster } from "@forthepeople/ui/components/ui/sonner";

function ThemedToaster() {
  const { resolved } = useTheme();

  return <Toaster theme={resolved} position="top-center" />;
}

export function RootLayout() {
  return (
    <ThemeProvider storageKey="auth-theme">
      <TextSizeProvider storageKey="auth-text-size">
        <Outlet />
        <ThemedToaster />
      </TextSizeProvider>
    </ThemeProvider>
  );
}
