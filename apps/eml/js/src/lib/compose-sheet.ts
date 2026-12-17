import { createContext } from "react";
import type { RefObject } from "react";

export const ComposeSheetContext = createContext<RefObject<HTMLElement | null>>({
  current: null,
});
