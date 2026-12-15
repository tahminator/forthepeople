import { SearchIcon, XIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useDebouncedInput } from "@/lib/hooks/use-debounced-input";

interface SearchFieldProps {
  committed: string;
  onCommit: (value: string) => void;
  label: string;
  placeholder: string;
}

export function SearchField({ committed, onCommit, label, placeholder }: SearchFieldProps) {
  const input = useDebouncedInput(committed, onCommit);

  return (
    <search className="relative block">
      <SearchIcon
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        type="search"
        enterKeyHint="search"
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        aria-label={label}
        placeholder={placeholder}
        value={input.value}
        className="h-10 rounded-[14px] px-9 [&::-webkit-search-cancel-button]:hidden"
        onChange={(event) => {
          input.setValue(event.target.value);
        }}
      />
      {input.value === "" ? null : (
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="Clear search"
          className="absolute top-1/2 right-1.5 -translate-y-1/2 text-muted-foreground"
          onClick={input.clear}
        >
          <XIcon />
        </Button>
      )}
    </search>
  );
}
