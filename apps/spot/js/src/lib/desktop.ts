declare global {
  interface ImportMetaEnv {
    readonly VITE_DESKTOP?: string;
  }
}

export const isDesktopApp = import.meta.env.VITE_DESKTOP === "true";

export function markMacWindow(): void {
  document.documentElement.toggleAttribute(
    "data-mac-window",
    isDesktopApp && navigator.userAgent.includes("Macintosh"),
  );
}
