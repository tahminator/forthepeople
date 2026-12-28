import { XIcon } from "lucide-react";
import { useId } from "react";
import type { ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Popover, PopoverAnchor, PopoverContent } from "@forthepeople/ui/components/ui/popover";
import { cn } from "@forthepeople/ui/lib/utils";

import { AddressSuggestionList } from "@/components/address-suggestion-list";
import { useAddressInput } from "@/lib/hooks/use-address-input";

function ClearButton({ label, onClear }: { label: string; onClear: () => void }) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      tabIndex={-1}
      aria-label={`Clear ${label.toLowerCase()}`}
      className="-mr-1 text-muted-foreground"
      onPointerDown={(event) => {
        event.preventDefault();
      }}
      onMouseDown={(event) => {
        event.preventDefault();
      }}
      onClick={onClear}
    >
      <XIcon />
    </Button>
  );
}

interface AddressFieldProps {
  label: string;
  name: string;
  value: string;
  placeholder: string;
  suggest: boolean;
  withRecents?: boolean;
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
  withRecents = false,
  leading,
  className,
  inputClassName,
  onChange,
  onCommit,
}: AddressFieldProps) {
  const listId = `${useId()}-list`;
  const input = useAddressInput({ value, enabled: suggest, withRecents, onChange, onCommit });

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
              "min-w-0 flex-1 bg-transparent type-body text-ellipsis outline-none placeholder:text-muted-foreground",
              inputClassName,
            )}
            onChange={(event) => {
              input.onTextChange(event.target.value);
            }}
            onKeyDown={input.onKeyDown}
            onFocus={input.onFocus}
            onBlur={input.onBlur}
          />
          {input.focused && value !== "" ? (
            <ClearButton
              label={label}
              onClear={() => {
                input.onTextChange("");
              }}
            />
          ) : null}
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
