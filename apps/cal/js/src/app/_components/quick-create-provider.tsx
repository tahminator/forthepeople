import { createContext, useContext } from "react";
import type { ReactNode } from "react";

import { useQuickCreateState } from "@/lib/hooks/use-quick-create";
import type { QuickCreate } from "@/lib/hooks/use-quick-create";

const QuickCreateContext = createContext<QuickCreate | null>(null);

export function QuickCreateProvider({ children }: { children: ReactNode }) {
  const quick = useQuickCreateState();

  return <QuickCreateContext.Provider value={quick}>{children}</QuickCreateContext.Provider>;
}

export function useQuickCreate() {
  const quick = useContext(QuickCreateContext);

  if (quick === null) {
    throw new Error("useQuickCreate must be used within QuickCreateProvider");
  }

  return quick;
}
