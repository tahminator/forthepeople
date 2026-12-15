import { useState } from "react";

interface CardState {
  expanded: boolean;
  recipients: boolean;
}

export function useMessageCard(initiallyExpanded: boolean) {
  const [state, setState] = useState<CardState>({
    expanded: initiallyExpanded,
    recipients: false,
  });

  return {
    expanded: state.expanded,
    showRecipients: state.recipients,
    expand: () => {
      setState((current) => ({ ...current, expanded: true }));
    },
    toggleRecipients: () => {
      setState((current) => ({ ...current, recipients: !current.recipients }));
    },
  };
}
