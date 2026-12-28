import { HistoryIcon, MapPinIcon } from "lucide-react";

import { cn } from "@forthepeople/ui/lib/utils";

import type { AddressSuggestion } from "@/lib/hooks/use-address-input";

interface AddressSuggestionListProps {
  id: string;
  suggestions: AddressSuggestion[];
  active: number;
  onPick: (suggestion: AddressSuggestion) => void;
}

export function AddressSuggestionList({
  id,
  suggestions,
  active,
  onPick,
}: AddressSuggestionListProps) {
  return (
    <div
      id={id}
      role="listbox"
      aria-label="Address suggestions"
      className="flex max-h-72 flex-col overflow-y-auto"
    >
      {suggestions.map((suggestion, index) => (
        <button
          key={suggestion.text}
          id={`${id}-${index}`}
          type="button"
          role="option"
          tabIndex={-1}
          aria-selected={index === active}
          className={cn(
            "flex min-h-11 w-full items-center gap-3 rounded-2xl px-3 py-1.5 text-left",
            index === active ? "bg-accent" : null,
          )}
          onPointerDown={(event) => {
            event.preventDefault();
          }}
          onMouseDown={(event) => {
            event.preventDefault();
          }}
          onClick={() => {
            onPick(suggestion);
          }}
        >
          {suggestion.recent ? (
            <HistoryIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          ) : (
            <MapPinIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          )}
          <span className="flex min-w-0 flex-col">
            <span className="truncate type-body">
              {suggestion.mainText === "" ? suggestion.text : suggestion.mainText}
            </span>
            {suggestion.secondaryText === "" ? null : (
              <span className="truncate type-footnote text-muted-foreground">
                {suggestion.secondaryText}
              </span>
            )}
          </span>
        </button>
      ))}
    </div>
  );
}
