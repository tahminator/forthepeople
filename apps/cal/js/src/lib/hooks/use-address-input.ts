import { useState } from "react";
import type { KeyboardEvent } from "react";

import { useDebouncedValue } from "@forthepeople/ui/lib/hooks/use-debounced-value";

import { useReadRecentPlaces } from "@/lib/queries/events";
import { usePlaceSuggestions } from "@/lib/queries/travel";
import { placeParts } from "@/lib/travel-format";
import type { PlaceSuggestion } from "@/lib/types/api";

export interface AddressSuggestion extends PlaceSuggestion {
  recent: boolean;
}

interface AddressInputState {
  active: number;
  focused: boolean;
  typed: boolean;
  dismissed: boolean;
  recents: string[];
}

const idle: AddressInputState = {
  active: -1,
  focused: false,
  typed: false,
  dismissed: false,
  recents: [],
};

const suggestDebounceMs = 300;
const minQueryLength = 3;
const recentsWhenEmpty = 5;
const recentsWhenTyping = 2;

interface AddressInputOptions {
  value: string;
  enabled: boolean;
  withRecents: boolean;
  onChange: (value: string) => void;
  onCommit?: ((value: string) => void) | undefined;
}

function recentSuggestions(state: AddressInputState, value: string): AddressSuggestion[] {
  const query = value.trim().toLowerCase();

  if (query !== "" && !state.typed) {
    return [];
  }

  return state.recents
    .filter((place) => place.toLowerCase().includes(query))
    .slice(0, query === "" ? recentsWhenEmpty : recentsWhenTyping)
    .map((place) => {
      const { name, detail } = placeParts(place);

      return { text: place, mainText: name, secondaryText: detail, recent: true };
    });
}

function mergeSuggestions(
  recents: AddressSuggestion[],
  places: PlaceSuggestion[],
): AddressSuggestion[] {
  const known = new Set(recents.map((suggestion) => suggestion.text.toLowerCase()));

  return [
    ...recents,
    ...places
      .filter((place) => !known.has(place.text.toLowerCase()))
      .map(({ text, mainText, secondaryText }) => ({
        text,
        mainText,
        secondaryText,
        recent: false,
      })),
  ];
}

export function useAddressInput({
  value,
  enabled,
  withRecents,
  onChange,
  onCommit,
}: AddressInputOptions) {
  const [state, setState] = useState(idle);
  const readRecentPlaces = useReadRecentPlaces();
  const query = useDebouncedValue(state.typed ? value : "", suggestDebounceMs);
  const places = usePlaceSuggestions(query, enabled && state.focused && state.typed);
  const found =
    state.typed && value.trim().length >= minQueryLength ? (places.data?.items ?? []) : [];
  const suggestions = mergeSuggestions(recentSuggestions(state, value), found);
  const open = state.focused && !state.dismissed && suggestions.length > 0;

  const pick = (suggestion: AddressSuggestion) => {
    onChange(suggestion.text);
    setState((current) => ({ ...current, active: -1, typed: false, dismissed: true }));
    onCommit?.(suggestion.text);
  };

  return {
    open,
    active: state.active,
    focused: state.focused,
    suggestions,
    pick,
    onTextChange: (next: string) => {
      onChange(next);
      setState((current) => ({ ...current, active: -1, typed: true, dismissed: false }));
    },
    onFocus: () => {
      setState({ ...idle, focused: true, recents: withRecents ? readRecentPlaces() : [] });
    },
    onBlur: () => {
      setState(idle);
      onCommit?.(value);
    },
    onKeyDown: (event: KeyboardEvent<HTMLInputElement>) => {
      const chosen = suggestions[state.active];

      if ((event.key === "ArrowDown" || event.key === "ArrowUp") && open) {
        event.preventDefault();
        const next = state.active + (event.key === "ArrowDown" ? 1 : -1);

        setState((current) => ({
          ...current,
          active: next < 0 ? suggestions.length - 1 : next % suggestions.length,
        }));
      } else if (event.key === "Enter") {
        event.preventDefault();

        if (open && chosen !== undefined) {
          pick(chosen);
        } else {
          setState((current) => ({ ...current, typed: false, dismissed: true }));
          onCommit?.(value);
        }
      } else if (event.key === "Escape" && open) {
        event.preventDefault();
        setState((current) => ({ ...current, dismissed: true }));
      }
    },
  };
}
