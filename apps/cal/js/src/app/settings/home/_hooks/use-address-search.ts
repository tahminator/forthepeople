import { useState } from "react";

import { useDebouncedInput } from "@forthepeople/ui/lib/hooks/use-debounced-input";

export function useAddressSearch() {
  const [committed, setCommitted] = useState("");
  const input = useDebouncedInput(committed, setCommitted);

  return { ...input, committed };
}
