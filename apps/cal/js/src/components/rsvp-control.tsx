import { MessageSquareTextIcon } from "lucide-react";
import { useId, useState } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import type { AttendeeStatus, RsvpStatus } from "@/lib/types/calendar";

interface RsvpControlProps {
  value?: AttendeeStatus | undefined;
  note?: string;
  disabled?: boolean;
  onRespond: (status: RsvpStatus, comment: string) => void;
}

const options: readonly { value: RsvpStatus; label: string }[] = [
  { value: "accepted", label: "Going" },
  { value: "tentative", label: "Maybe" },
  { value: "declined", label: "No" },
];

const noteLimit = 1000;

function focusOnMount(node: HTMLTextAreaElement | null) {
  node?.focus({ preventScroll: true });
}

function DeclineNote({
  initial,
  declined,
  disabled,
  onCancel,
  onSend,
}: {
  initial: string;
  declined: boolean;
  disabled: boolean;
  onCancel: () => void;
  onSend: (comment: string) => void;
}) {
  const id = useId();
  const [draft, setDraft] = useState(initial);

  return (
    <form
      className="flex flex-col gap-2 rounded-[20px] bg-secondary p-3"
      onSubmit={(event) => {
        event.preventDefault();
        onSend(draft.trim());
      }}
    >
      <label htmlFor={id} className="sr-only">
        Note for the organizer
      </label>
      <textarea
        id={id}
        rows={2}
        maxLength={noteLimit}
        ref={focusOnMount}
        placeholder="Add a note (optional)"
        value={draft}
        onChange={(event) => {
          setDraft(event.target.value);
        }}
        onKeyDown={(event) => {
          if (event.key === "Escape") {
            event.stopPropagation();
            onCancel();
          }

          if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
            event.preventDefault();
            onSend(draft.trim());
          }
        }}
        className="min-h-12 w-full resize-none bg-transparent type-body outline-none placeholder:text-muted-foreground"
      />
      <div className="flex items-center justify-end gap-2">
        <Button type="button" variant="ghost" size="sm" disabled={disabled} onClick={onCancel}>
          Cancel
        </Button>
        <Button type="submit" variant="destructive" size="sm" disabled={disabled}>
          {declined ? "Update" : "Decline"}
        </Button>
      </div>
    </form>
  );
}

function DeclineNoteSummary({
  note,
  disabled,
  onEdit,
}: {
  note: string;
  disabled: boolean;
  onEdit: () => void;
}) {
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={onEdit}
      className="flex min-h-11 w-full items-center gap-3 rounded-[20px] bg-secondary px-3 py-2 text-left outline-none focus-visible:ring-4 focus-visible:ring-ring/35 disabled:opacity-50"
    >
      <MessageSquareTextIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
      <span
        className={cn(
          "line-clamp-2 min-w-0 flex-1 type-subheadline",
          note === "" ? "text-muted-foreground" : "text-foreground",
        )}
      >
        {note === "" ? "Add a note" : note}
      </span>
      <span className="shrink-0 type-subheadline font-medium text-primary">
        {note === "" ? "Add" : "Edit"}
      </span>
    </button>
  );
}

export function RsvpControl({ value, note = "", disabled = false, onRespond }: RsvpControlProps) {
  const [composing, setComposing] = useState(false);
  const declined = value === "declined";

  return (
    <div className="flex flex-col gap-2">
      <fieldset className="grid grid-cols-3 gap-1 rounded-full border-0 bg-secondary p-1">
        <legend className="sr-only">Respond to invitation</legend>
        {options.map((option) => {
          const selected = value === option.value || (composing && option.value === "declined");

          return (
            <button
              key={option.value}
              type="button"
              aria-pressed={selected}
              aria-expanded={option.value === "declined" ? composing : undefined}
              disabled={disabled}
              onClick={() => {
                if (option.value === "declined") {
                  setComposing(!composing);

                  return;
                }

                setComposing(false);
                onRespond(option.value, "");
              }}
              className={cn(
                "min-h-8 rounded-full px-3 type-subheadline font-medium transition-colors outline-none focus-visible:ring-4 focus-visible:ring-ring/35 disabled:opacity-50",
                selected
                  ? "bg-card text-foreground shadow-xs"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              {option.label}
            </button>
          );
        })}
      </fieldset>
      {composing ? (
        <DeclineNote
          initial={declined ? note : ""}
          declined={declined}
          disabled={disabled}
          onCancel={() => {
            setComposing(false);
          }}
          onSend={(comment) => {
            setComposing(false);
            onRespond("declined", comment);
          }}
        />
      ) : null}
      {!composing && declined ? (
        <DeclineNoteSummary
          note={note}
          disabled={disabled}
          onEdit={() => {
            setComposing(true);
          }}
        />
      ) : null}
    </div>
  );
}
