import { Trash2Icon } from "lucide-react";
import { useNavigate } from "react-router";
import { toast } from "sonner";

import { ListRow, ListRowLabel } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { errorMessage } from "@/lib/errors";
import { useDeleteDraft } from "@/lib/queries/drafts";
import type { EventDraft } from "@/lib/types/api";

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

export function DraftRow({ draft }: { draft: EventDraft }) {
  const navigate = useNavigate();
  const deleteDraft = useDeleteDraft();

  return (
    <ListRow className="justify-between">
      <button
        type="button"
        className="min-w-0 flex-1 text-left outline-none"
        onClick={() => {
          void navigate(`/compose/${draft.id}`, { state: { backLabel: "Drafts" } });
        }}
      >
        <ListRowLabel
          title={draft.summary === "" ? "Untitled event" : draft.summary}
          subtitle={dateFormat.format(new Date(draft.start))}
        />
      </button>
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label="Discard draft"
        className="text-destructive"
        disabled={deleteDraft.isPending}
        onClick={() => {
          deleteDraft.mutate(
            { params: { path: { draftId: draft.id } } },
            {
              onError: (error) => {
                toast.error("Couldn’t discard draft", { description: errorMessage(error) });
              },
            },
          );
        }}
      >
        <Trash2Icon className="size-4" />
      </Button>
    </ListRow>
  );
}
