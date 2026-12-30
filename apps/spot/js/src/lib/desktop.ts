declare global {
  interface ImportMetaEnv {
    readonly VITE_DESKTOP?: string;
  }
}

export const isDesktopApp = import.meta.env.VITE_DESKTOP === "true";
