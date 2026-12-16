import { SearchIcon, SlidersHorizontalIcon, XIcon } from "lucide-react";
import { useRef, useState } from "react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { useDebouncedInput } from "@/lib/hooks/use-debounced-input";

export interface SearchDirective {
  token: string;
  label: string;
  hint?: string;
}

interface SearchFieldProps {
  committed: string;
  onCommit: (value: string) => void;
  label: string;
  placeholder: string;
  directives?: readonly SearchDirective[];
}

const emptyDirectives: readonly SearchDirective[] = [];

function insertToken(current: string, token: string): string {
  if (current.trim() === "") {
    return token;
  }

  return /\s$/u.test(current) ? `${current}${token}` : `${current} ${token}`;
}

function inputPadding(hasClear: boolean, hasDirectives: boolean): string {
  if (hasClear && hasDirectives) {
    return "pl-9 pr-18";
  }

  if (hasClear || hasDirectives) {
    return "pl-9 pr-10";
  }

  return "pl-9 pr-3";
}

function DirectivePicker({
  directives,
  onSelect,
  onFocusInput,
}: {
  directives: readonly SearchDirective[];
  onSelect: (token: string) => void;
  onFocusInput: () => void;
}) {
  const [open, setOpen] = useState(false);
  const refocusInputRef = useRef(false);

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          aria-label="Search filters"
          className="text-muted-foreground"
        >
          <SlidersHorizontalIcon />
        </Button>
      </PopoverTrigger>
      <PopoverContent
        align="end"
        className="w-80 max-w-[calc(100vw-2rem)] p-3"
        onCloseAutoFocus={(event) => {
          if (refocusInputRef.current) {
            event.preventDefault();
            refocusInputRef.current = false;
            onFocusInput();
          }
        }}
      >
        <p className="type-caption1 font-medium text-muted-foreground">Search filters</p>
        <div className="flex flex-wrap gap-1.5">
          {directives.map((directive) => (
            <Button
              key={directive.token}
              type="button"
              variant="outline"
              size="xs"
              title={directive.label}
              aria-label={`${directive.label}: ${directive.token}`}
              className="h-7 rounded-full px-2.5 font-normal"
              onClick={() => {
                refocusInputRef.current = true;
                onSelect(directive.token);
                setOpen(false);
              }}
            >
              <span className="font-mono font-semibold">{directive.token}</span>
              {directive.hint === undefined ? null : (
                <span className="text-muted-foreground">{directive.hint}</span>
              )}
            </Button>
          ))}
        </div>
      </PopoverContent>
    </Popover>
  );
}

export function SearchField({
  committed,
  onCommit,
  label,
  placeholder,
  directives = emptyDirectives,
}: SearchFieldProps) {
  const input = useDebouncedInput(committed, onCommit);
  const inputRef = useRef<HTMLInputElement>(null);
  const hasDirectives = directives.length > 0;
  const hasClear = input.value !== "";

  return (
    <search className="relative block">
      <SearchIcon
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        ref={inputRef}
        type="search"
        enterKeyHint="search"
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        aria-label={label}
        placeholder={placeholder}
        value={input.value}
        className={`h-10 rounded-[14px] ${inputPadding(hasClear, hasDirectives)} [&::-webkit-search-cancel-button]:hidden`}
        onChange={(event) => {
          input.setValue(event.target.value);
        }}
      />
      {hasClear || hasDirectives ? (
        <div className="absolute top-1/2 right-1.5 flex -translate-y-1/2 items-center gap-0.5">
          {hasClear ? (
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              aria-label="Clear search"
              className="text-muted-foreground"
              onClick={input.clear}
            >
              <XIcon />
            </Button>
          ) : null}
          {hasDirectives ? (
            <DirectivePicker
              directives={directives}
              onSelect={(token) => {
                input.setValue(insertToken(input.value, token));
              }}
              onFocusInput={() => {
                inputRef.current?.focus();
              }}
            />
          ) : null}
        </div>
      ) : null}
    </search>
  );
}
