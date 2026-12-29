import { XIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";

import { QuickCreateEventFields } from "@/app/_components/calendar/quick-create-event-fields";
import { QuickCreateTaskFields } from "@/app/_components/calendar/quick-create-task-fields";
import { outOfOfficeTitle } from "@/lib/draft-fields";
import type { DraftFormState } from "@/lib/draft-fields";
import type { SheetSnap } from "@/lib/hooks/use-sheet-drag";
import type { QuickDraft, QuickTask } from "@/lib/quick-draft";
import type { TaskList } from "@/lib/types/api";

export function QuickCreateHeader({
  snap,
  busy,
  onCancel,
  onSave,
}: {
  snap: SheetSnap;
  busy: boolean;
  onCancel: () => void;
  onSave: () => void;
}) {
  return (
    <div data-sheet-toggle="" className="cursor-grab active:cursor-grabbing">
      <button
        type="button"
        data-sheet-handle=""
        aria-label={snap === "full" ? "Collapse" : "Expand"}
        className="block h-8 w-full pt-2.5 outline-none"
      >
        <span className="mx-auto block h-1.25 w-9 rounded-full bg-label-tertiary" />
      </button>
      <div className="flex items-center justify-between px-4">
        <Button
          variant="ghost"
          size="icon-lg"
          className="rounded-full glass-sm text-foreground"
          aria-label="Discard"
          onClick={onCancel}
        >
          <XIcon />
        </Button>
        <Button className="h-10 rounded-full px-5" disabled={busy} onClick={onSave}>
          {busy ? <Spinner /> : null}
          Save
        </Button>
      </div>
    </div>
  );
}

function titlePlaceholder(draft: QuickDraft): string {
  if (draft.task !== null) {
    return "New Task";
  }

  return draft.form.eventType === "outOfOffice" ? outOfOfficeTitle : "New Event";
}

function TitleField({
  form,
  placeholder,
  onChange,
  onSave,
}: {
  form: DraftFormState;
  placeholder: string;
  onChange: (form: DraftFormState) => void;
  onSave: () => void;
}) {
  return (
    <form
      className="px-5 pt-4"
      onSubmit={(event) => {
        event.preventDefault();
        onSave();
      }}
    >
      <input
        aria-label="Title"
        placeholder={placeholder}
        value={form.summary}
        enterKeyHint="done"
        onChange={(event) => {
          onChange({ ...form, summary: event.target.value });
        }}
        className="w-full bg-transparent type-title2 font-semibold outline-none placeholder:text-muted-foreground"
      />
    </form>
  );
}

interface QuickCreatePeekFieldsProps {
  draft: QuickDraft;
  expanded: boolean;
  taskLists: TaskList[];
  onChange: (form: DraftFormState) => void;
  onTaskChange: (task: QuickTask) => void;
  onExpand: () => void;
  onSave: () => void;
}

export function QuickCreatePeekFields({
  draft,
  expanded,
  taskLists,
  onChange,
  onTaskChange,
  onExpand,
  onSave,
}: QuickCreatePeekFieldsProps) {
  const { form } = draft;

  return (
    <>
      <TitleField
        form={form}
        placeholder={titlePlaceholder(draft)}
        onChange={onChange}
        onSave={onSave}
      />
      <div className="mx-4 mt-3 divide-y divide-border/40 overflow-hidden rounded-2xl bg-card/80">
        {draft.task === null ? (
          <QuickCreateEventFields
            draft={draft}
            expanded={expanded}
            onChange={onChange}
            onExpand={onExpand}
          />
        ) : (
          <QuickCreateTaskFields task={draft.task} lists={taskLists} onChange={onTaskChange} />
        )}
      </div>
    </>
  );
}
