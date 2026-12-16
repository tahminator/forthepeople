import { createContext, useContext } from "react";
import type { ReactNode } from "react";

import { useTextSizeState } from "@/lib/hooks/use-text-size";
import type { TextSizeState } from "@/lib/hooks/use-text-size";

const TextSizeContext = createContext<TextSizeState | null>(null);

export function TextSizeProvider({ children }: { children: ReactNode }) {
  const textSize = useTextSizeState();

  return <TextSizeContext.Provider value={textSize}>{children}</TextSizeContext.Provider>;
}

export function useTextSize() {
  const textSize = useContext(TextSizeContext);

  if (textSize === null) {
    throw new Error("useTextSize must be used within TextSizeProvider");
  }

  return textSize;
}
