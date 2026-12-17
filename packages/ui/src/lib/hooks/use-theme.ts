import { useEffect, useState } from "react";

type ThemePreference = "dark" | "light" | "system";

function getStoredPreference(storageKey: string): ThemePreference {
  const stored = globalThis.localStorage.getItem(storageKey);

  return stored === "dark" || stored === "light" || stored === "system" ? stored : "system";
}

export function useThemeState(storageKey: string) {
  const [state, setState] = useState(() => ({
    preference: getStoredPreference(storageKey),
    systemDark: globalThis.matchMedia("(prefers-color-scheme: dark)").matches,
  }));

  useEffect(() => {
    const mediaQuery = globalThis.matchMedia("(prefers-color-scheme: dark)");
    const onChange = (event: MediaQueryListEvent) => {
      setState((current) => ({ ...current, systemDark: event.matches }));
    };

    mediaQuery.addEventListener("change", onChange);

    return () => {
      mediaQuery.removeEventListener("change", onChange);
    };
  }, []);

  const resolved: "light" | "dark" =
    state.preference === "dark" || (state.preference === "system" && state.systemDark)
      ? "dark"
      : "light";

  useEffect(() => {
    const isDark = resolved === "dark";

    globalThis.document.documentElement.classList.toggle("dark", isDark);
    globalThis.document.documentElement.style.colorScheme = resolved;
  }, [resolved]);

  return {
    preference: state.preference,
    resolved,
    setPreference: (preference: ThemePreference) => {
      globalThis.localStorage.setItem(storageKey, preference);
      setState((current) => ({ ...current, preference }));
    },
  };
}
