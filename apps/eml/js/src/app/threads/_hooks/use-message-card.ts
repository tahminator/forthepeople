import { useState } from "react";

export function useMessageCard(initiallyExpanded: boolean) {
  const [state, setState] = useState({ expanded: initiallyExpanded, details: false });

  return {
    expanded: state.expanded,
    details: state.details,
    expand: () => {
      setState((current) => ({ ...current, expanded: true }));
    },
    toggleDetails: () => {
      setState((current) => ({ ...current, details: !current.details }));
    },
  };
}
