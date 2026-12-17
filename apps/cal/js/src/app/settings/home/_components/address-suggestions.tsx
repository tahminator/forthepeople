import { MapPinIcon, TextCursorInputIcon } from "lucide-react";

import { ListButtonRow, ListSection } from "@forthepeople/ui/components/list-section";

import type { PlaceSuggestion } from "@/lib/types/api";

interface AddressSuggestionsProps {
  typed: string;
  suggestions: readonly PlaceSuggestion[];
  disabled: boolean;
  onPick: (address: string) => void;
}

export function AddressSuggestions({
  typed,
  suggestions,
  disabled,
  onPick,
}: AddressSuggestionsProps) {
  const text = typed.trim();

  if (text === "") {
    return null;
  }

  return (
    <ListSection header="Suggestions">
      {suggestions.map((suggestion) => (
        <ListButtonRow
          key={suggestion.text}
          disabled={disabled}
          leading={<MapPinIcon aria-hidden="true" className="size-5 text-muted-foreground" />}
          title={suggestion.mainText === "" ? suggestion.text : suggestion.mainText}
          subtitle={suggestion.secondaryText === "" ? undefined : suggestion.secondaryText}
          onClick={() => {
            onPick(suggestion.text);
          }}
        />
      ))}
      <ListButtonRow
        disabled={disabled}
        leading={
          <TextCursorInputIcon aria-hidden="true" className="size-5 text-muted-foreground" />
        }
        title={`Use “${text}”`}
        onClick={() => {
          onPick(text);
        }}
      />
    </ListSection>
  );
}
