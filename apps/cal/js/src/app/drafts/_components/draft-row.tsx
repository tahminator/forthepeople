import { Trash2Icon } from "lucide-react";
import { toast } from "sonner";

import { ListLinkRow } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useDeleteDraft } from "@/lib/queries/drafts";
import type { EventDraft } from "@/lib/types/api";

const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

export function DraftRow({ draft }: { draft: EventDraft }) {
  return (
    <ListLinkRow
      to={`/compose/${draft.id}`}
      state={{ backLabel: "Drafts" }}
      title={draft.summary === "" ? "Untitled event" : draft.summary}
      subtitle={dateFormat.format(new Date(draft.start))}
      accessory={<DiscardDraftButton draftId={draft.id} />}
    />
  );
}

function DiscardDraftButton({ draftId }: { draftId: string }) {
  const deleteDraft = useDeleteDraft();

  return (
    <Button
      variant="ghost"
      size="icon-sm"
      aria-label="Discard draft"
      className="text-destructive"
      disabled={deleteDraft.isPending}
      onClick={() => {
        deleteDraft.mutate(
          { params: { path: { draftId } } },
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
  );
}
