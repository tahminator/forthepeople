import { useState } from "react";
import type { KeyboardEvent } from "react";

import { useDebouncedValue } from "@forthepeople/ui/lib/hooks/use-debounced-value";

import { usePlaceSuggestions } from "@/lib/queries/travel";
import type { PlaceSuggestion } from "@/lib/types/api";

interface AddressInputState {
  active: number;
  focused: boolean;
  typed: boolean;
}

const idle: AddressInputState = { active: -1, focused: false, typed: false };

const suggestDebounceMs = 300;

interface AddressInputOptions {
  value: string;
  enabled: boolean;
  onChange: (value: string) => void;
  onCommit?: ((value: string) => void) | undefined;
}

export function useAddressInput({ value, enabled, onChange, onCommit }: AddressInputOptions) {
  const [state, setState] = useState(idle);
  const query = useDebouncedValue(state.typed ? value : "", suggestDebounceMs);
  const places = usePlaceSuggestions(query, enabled && state.focused && state.typed);
  const suggestions: PlaceSuggestion[] =
    state.typed && value.trim().length >= 3 ? (places.data?.items ?? []) : [];
  const open = state.focused && state.typed && suggestions.length > 0;

  const pick = (suggestion: PlaceSuggestion) => {
    onChange(suggestion.text);
    setState((current) => ({ ...current, active: -1, typed: false }));
    onCommit?.(suggestion.text);
  };

  return {
    open,
    active: state.active,
    suggestions,
    pick,
    onTextChange: (next: string) => {
      onChange(next);
      setState((current) => ({ ...current, active: -1, typed: true }));
    },
    onFocus: () => {
      setState((current) => ({ ...current, focused: true }));
    },
    onBlur: () => {
      setState(idle);
      onCommit?.(value);
    },
    onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => {
      const chosen = suggestions[state.active];

      if ((event.key === "ArrowDown" || event.key === "ArrowUp") && open) {
        event.preventDefault();
        const step = event.key === "ArrowDown" ? 1 : -1;

        setState((current) => ({
          ...current,
          active: (current.active + step + suggestions.length) % suggestions.length,
        }));
      } else if (event.key === "Enter") {
        event.preventDefault();

        if (open && chosen !== undefined) {
          pick(chosen);
        } else {
          setState((current) => ({ ...current, typed: false }));
          onCommit?.(value);
        }
      } else if (event.key === "Escape" && open) {
        event.preventDefault();
        setState((current) => ({ ...current, typed: false }));
      }
    },
  };
}
