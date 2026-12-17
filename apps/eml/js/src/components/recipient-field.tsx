import { XIcon } from "lucide-react";
import { useId } from "react";
import type { ReactNode } from "react";

import { Label } from "@forthepeople/ui/components/ui/label";
import { Popover, PopoverAnchor, PopoverContent } from "@forthepeople/ui/components/ui/popover";
import { cn } from "@forthepeople/ui/lib/utils";

import { useRecipientInput } from "@/lib/hooks/use-recipient-input";
import { recipientLabel } from "@/lib/recipients";
import type { Recipient } from "@/lib/recipients";
import type { Contact } from "@/lib/types/api";

interface RecipientChipProps {
  recipient: Recipient;
  onRemove: () => void;
}

function RecipientChip({ recipient, onRemove }: RecipientChipProps) {
  return (
    <li
      className={cn(
        "flex max-w-full items-center gap-0.5 rounded-full py-0.5 pr-0.5 pl-2.5 type-subheadline",
        recipient.valid ? "bg-primary/15 text-primary" : "bg-destructive/15 text-destructive",
      )}
    >
      <span className="truncate">{recipientLabel(recipient)}</span>
      {recipient.valid ? null : <span className="sr-only">(invalid address)</span>}
      <button
        type="button"
        aria-label={`Remove ${recipient.email}`}
        className="flex size-6 shrink-0 items-center justify-center rounded-full outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
        onClick={onRemove}
      >
        <XIcon className="size-3.5" />
      </button>
    </li>
  );
}

interface SuggestionListProps {
  id: string;
  suggestions: Contact[];
  active: number;
  searching: boolean;
  onPick: (contact: Contact) => void;
}

function SuggestionList({ id, suggestions, active, searching, onPick }: SuggestionListProps) {
  return (
    <div
      id={id}
      role="listbox"
      aria-label="Suggestions"
      className="flex max-h-64 flex-col overflow-y-auto"
    >
      {suggestions.length === 0 && searching ? (
        <div className="px-3 py-2 type-footnote text-muted-foreground">Searching contacts…</div>
      ) : null}
      {suggestions.map((contact, index) => (
        <button
          key={contact.email}
          id={`${id}-${index}`}
          type="button"
          role="option"
          tabIndex={-1}
          aria-selected={index === active}
          className={cn(
            "flex min-h-11 w-full flex-col justify-center rounded-2xl px-3 py-1.5 text-left",
            index === active ? "bg-accent" : null,
          )}
          onPointerDown={(event) => {
            event.preventDefault();
          }}
          onMouseDown={(event) => {
            event.preventDefault();
          }}
          onClick={() => {
            onPick(contact);
          }}
        >
          <span className="w-full truncate type-body">
            {contact.name.length > 0 ? contact.name : contact.email}
          </span>
          {contact.name.length > 0 ? (
            <span className="w-full truncate type-footnote text-muted-foreground">
              {contact.email}
            </span>
          ) : null}
        </button>
      ))}
    </div>
  );
}

interface SuggestionPopoverProps {
  id: string;
  suggestions: Contact[];
  active: number;
  searching: boolean;
  onPick: (contact: Contact) => void;
}

function SuggestionPopover({ id, suggestions, active, searching, onPick }: SuggestionPopoverProps) {
  return (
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
      <SuggestionList
        id={id}
        suggestions={suggestions}
        active={active}
        searching={searching}
        onPick={onPick}
      />
    </PopoverContent>
  );
}

interface RecipientFieldProps {
  label: string;
  recipients: Recipient[];
  onChange: (next: Recipient[]) => void;
  action?: ReactNode;
}

export function RecipientField({ label, recipients, onChange, action }: RecipientFieldProps) {
  const id = useId();
  const listId = `${id}-list`;
  const input = useRecipientInput(recipients, onChange);

  return (
    <Popover open={input.open}>
      <PopoverAnchor asChild>
        <div className="relative flex min-h-12 items-start gap-3 px-4 py-2 not-first:before:absolute not-first:before:top-0 not-first:before:right-4 not-first:before:left-4 not-first:before:h-px not-first:before:bg-border">
          <Label
            htmlFor={id}
            className="w-14 shrink-0 pt-2 type-subheadline font-normal text-muted-foreground"
          >
            {label}
          </Label>
          <div className="flex min-h-8 min-w-0 flex-1 flex-wrap items-center gap-1.5 py-0.5">
            {recipients.length === 0 ? null : (
              <ul aria-label={`${label} recipients`} className="contents">
                {recipients.map((recipient, index) => (
                  <RecipientChip
                    key={recipient.email}
                    recipient={recipient}
                    onRemove={() => {
                      input.remove(index);
                    }}
                  />
                ))}
              </ul>
            )}
            <input
              id={id}
              type="text"
              inputMode="email"
              autoComplete="off"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              role="combobox"
              aria-expanded={input.open}
              aria-controls={listId}
              aria-autocomplete="list"
              aria-activedescendant={
                input.open && input.active >= 0 ? `${listId}-${input.active}` : undefined
              }
              value={input.text}
              className="h-7 min-w-20 flex-1 bg-transparent type-body outline-none"
              onChange={(event) => {
                input.onTextChange(event.target.value);
              }}
              onKeyDown={input.onKeyDown}
              onPaste={input.onPaste}
              onFocus={input.onFocus}
              onBlur={input.onBlur}
            />
          </div>
          {action === undefined || action === null ? null : (
            <div className="shrink-0 pt-0.5">{action}</div>
          )}
        </div>
      </PopoverAnchor>
      <SuggestionPopover
        id={listId}
        suggestions={input.suggestions}
        active={input.active}
        searching={input.searching}
        onPick={input.pick}
      />
    </Popover>
  );
}
