import { useEffect, useEffectEvent, useState } from "react";

const delayMs = 300;

export function useDebouncedInput(committed: string, commit: (value: string) => void) {
  const [state, setState] = useState({ value: committed, base: committed });
  const handleCommit = useEffectEvent(commit);

  if (committed !== state.base) {
    setState({ value: committed, base: committed });
  }

  useEffect(() => {
    const timer =
      state.value === state.base
        ? null
        : setTimeout(() => {
            handleCommit(state.value);
          }, delayMs);

    return () => {
      if (timer !== null) {
        clearTimeout(timer);
      }
    };
  }, [state.value, state.base]);

  return {
    value: state.value,
    setValue: (value: string) => {
      setState((current) => ({ ...current, value }));
    },
    clear: () => {
      setState({ value: "", base: "" });
      commit("");
    },
  };
}
