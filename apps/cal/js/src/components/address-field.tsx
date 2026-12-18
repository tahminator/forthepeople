import { MapPinIcon } from "lucide-react";
import { useId } from "react";
import type { ReactNode } from "react";

import { Popover, PopoverAnchor, PopoverContent } from "@forthepeople/ui/components/ui/popover";
import { cn } from "@forthepeople/ui/lib/utils";

import { useAddressInput } from "@/lib/hooks/use-address-input";
import type { PlaceSuggestion } from "@/lib/types/api";

interface AddressSuggestionListProps {
  id: string;
  suggestions: PlaceSuggestion[];
  active: number;
  onPick: (suggestion: PlaceSuggestion) => void;
}

function AddressSuggestionList({ id, suggestions, active, onPick }: AddressSuggestionListProps) {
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
          <MapPinIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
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

interface AddressFieldProps {
  label: string;
  name: string;
  value: string;
  placeholder: string;
  suggest: boolean;
  leading?: ReactNode;
  className?: string;
  inputClassName?: string;
  onChange: (value: string) => void;
  onCommit?: (value: string) => void;
}

export function AddressField({
  label,
  name,
  value,
  placeholder,
  suggest,
  leading,
  className,
  inputClassName,
  onChange,
  onCommit,
}: AddressFieldProps) {
  const listId = `${useId()}-list`;
  const input = useAddressInput({ value, enabled: suggest, onChange, onCommit });

  return (
    <Popover open={input.open}>
      <PopoverAnchor asChild>
        <div className={cn("flex min-w-0 flex-1 items-center gap-3", className)}>
          {leading}
          <input
            aria-label={label}
            name={name}
            placeholder={placeholder}
            value={value}
            autoComplete="off"
            role="combobox"
            aria-expanded={input.open}
            aria-controls={listId}
            aria-autocomplete="list"
            aria-activedescendant={
              input.open && input.active >= 0 ? `${listId}-${input.active}` : undefined
            }
            className={cn(
              "min-w-0 flex-1 bg-transparent type-body outline-none placeholder:text-muted-foreground",
              inputClassName,
            )}
            onChange={(event) => {
              input.onTextChange(event.target.value);
            }}
            onKeyDown={input.onKeyDown}
            onFocus={input.onFocus}
            onBlur={input.onBlur}
          />
        </div>
      </PopoverAnchor>
      <PopoverContent
        align="start"
        className="w-(--radix-popover-trigger-width) gap-0 p-1"
        onOpenAutoFocus={(event) => {
          event.preventDefault();
        }}
        onInteractOutside={(event) => {
          event.preventDefault();
        }}
        onEscapeKeyDown={(event) => {
          event.preventDefault();
        }}
      >
        <AddressSuggestionList
          id={listId}
          suggestions={input.suggestions}
          active={input.active}
          onPick={input.pick}
        />
      </PopoverContent>
    </Popover>
  );
}
