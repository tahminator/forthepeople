import { useState } from "react";

export function useMessageCard(initiallyExpanded: boolean) {
  const [expanded, setExpanded] = useState(initiallyExpanded);

  return {
    expanded,
    expand: () => {
      setExpanded(true);
    },
  };
}
