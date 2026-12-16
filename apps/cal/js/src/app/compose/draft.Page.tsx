import { useLocation, useParams } from "react-router";

import { ComposeForm } from "@/app/compose/_components/compose-form";
import { ComposeSaveButton } from "@/app/compose/_components/compose-save-button";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { FormCardSkeleton } from "@/components/skeletons";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { useBackLabel } from "@/lib/hooks/use-back-label";
import { useDraftEditor } from "@/lib/hooks/use-draft-editor";
import { useCalendars } from "@/lib/queries/calendars";

function DraftBody({ state }: { state: ReturnType<typeof useDraftEditor> }) {
  const calendars = useCalendars();

  if (state.draft.isError) {
    return (
      <ErrorState
        title="Couldn’t load draft"
        error={state.draft.error}
        onRetry={state.draft.refetch}
      />
    );
  }

  if (state.draft.isPending || state.loaded === undefined || state.editor === null) {
    return <FormCardSkeleton />;
  }

  return (
    <>
      <ComposeForm
        draft={state.loaded}
        form={state.editor.form}
        calendars={calendars.data?.items ?? []}
        deleting={state.deleting}
        onChange={state.onChange}
        onDelete={state.onDelete}
      />
      <AlertDialog open={state.editor.conflictOpen} onOpenChange={state.setConflictOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Draft updated elsewhere</AlertDialogTitle>
            <AlertDialogDescription>
              This draft was changed in another session or window. Reload the latest version to
              continue editing.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogAction
              onClick={() => {
                void state.reloadDraft();
              }}
            >
              Reload draft
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}

export function DraftComposePage() {
  const { draftId = "" } = useParams();
  const backLabel = useBackLabel("Back");
  const state = useDraftEditor(draftId);
  const editing = state.draft.data?.mode === "edit";
  const location = useLocation();
  const entered =
    typeof location.state === "object" && location.state !== null && "entered" in location.state;

  return (
    <DetailPanel
      title={editing ? "Edit event" : "New event"}
      backLabel={backLabel}
      backTo="/"
      dismiss="close"
      motion={entered ? "still" : "zoom"}
      trailing={
        <ComposeSaveButton
          label={editing ? "Save" : "Add"}
          saving={state.saving}
          autoSaving={state.autoSaving}
          disabled={state.editor === null}
          onSave={state.onSave}
        />
      }
    >
      <DraftBody state={state} />
    </DetailPanel>
  );
}
