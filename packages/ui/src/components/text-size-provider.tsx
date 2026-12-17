import { createContext, useContext } from "react";
import type { ReactNode } from "react";

import { useTextSizeState } from "@forthepeople/ui/lib/hooks/use-text-size";
import type { TextSizeState } from "@forthepeople/ui/lib/hooks/use-text-size";

const TextSizeContext = createContext<TextSizeState | null>(null);

export function TextSizeProvider({
  storageKey,
  children,
}: {
  storageKey: string;
  children: ReactNode;
}) {
  const textSize = useTextSizeState(storageKey);

  return <TextSizeContext.Provider value={textSize}>{children}</TextSizeContext.Provider>;
}

export function useTextSize() {
  const textSize = useContext(TextSizeContext);

  if (textSize === null) {
    throw new Error("useTextSize must be used within TextSizeProvider");
  }

  return textSize;
}
