import { useLayoutEffect, useState } from "react";

export const textScales = [0.8, 0.9, 1, 1.15, 1.3, 1.5, 1.75] as const;

export type TextScale = (typeof textScales)[number];

export type TextSizePreference = "system" | TextScale;

export interface TextSizeState {
  preference: TextSizePreference;
  setPreference: (preference: TextSizePreference) => void;
}

function getStoredPreference(storageKey: string): TextSizePreference {
  const stored = globalThis.localStorage.getItem(storageKey);

  return textScales.find((scale) => String(scale) === stored) ?? "system";
}

export function useTextSizeState(storageKey: string): TextSizeState {
  const [preference, setState] = useState(() => getStoredPreference(storageKey));

  useLayoutEffect(() => {
    const { style } = globalThis.document.documentElement;

    if (preference === "system") {
      style.removeProperty("--type-scale");
    } else {
      style.setProperty("--type-scale", String(preference));
    }
  }, [preference]);

  return {
    preference,
    setPreference: (next: TextSizePreference) => {
      globalThis.localStorage.setItem(storageKey, String(next));
      setState(next);
    },
  };
}
