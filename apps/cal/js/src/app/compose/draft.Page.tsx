import { useLocation, useParams } from "react-router";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import { ComposeSkeleton } from "@forthepeople/ui/components/skeletons";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@forthepeople/ui/components/ui/alert-dialog";
import { useBackLabel } from "@forthepeople/ui/lib/hooks/use-back-label";

import { ComposeForm } from "@/app/compose/_components/compose-form";
import { ComposeSaveButton } from "@/app/compose/_components/compose-save-button";
import { useDraftEditor } from "@/lib/hooks/use-draft-editor";
import { useCalendars } from "@/lib/queries/calendars";

type DraftEditorState = ReturnType<typeof useDraftEditor>;

function DraftBody({ state }: { state: DraftEditorState }) {
  return (
    <QueryContent
      query={state.draft}
      skeleton={<ComposeSkeleton />}
      errorTitle="Couldn’t load draft"
    >
      {() =>
        state.loaded === undefined || state.editor === null ? (
          <ComposeSkeleton />
        ) : (
          <DraftEditor state={state} loaded={state.loaded} editor={state.editor} />
        )
      }
    </QueryContent>
  );
}

interface DraftEditorProps {
  state: DraftEditorState;
  loaded: NonNullable<DraftEditorState["loaded"]>;
  editor: NonNullable<DraftEditorState["editor"]>;
}

function DraftEditor({ state, loaded, editor }: DraftEditorProps) {
  const calendars = useCalendars();

  return (
    <>
      <ComposeForm
        draft={loaded}
        form={editor.form}
        calendars={calendars.data?.items ?? []}
        deleting={state.deleting}
        onChange={state.onChange}
        onDelete={state.onDelete}
      />
      <AlertDialog open={editor.conflictOpen} onOpenChange={state.setConflictOpen}>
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

function panelTitle(outOfOffice: boolean, editing: boolean): string {
  if (outOfOffice) {
    return "Out of office";
  }

  return editing ? "Edit event" : "New event";
}

export function DraftComposePage() {
  const { draftId = "" } = useParams();
  const backLabel = useBackLabel("Back");
  const state = useDraftEditor(draftId);
  const editing = state.draft.data?.mode === "edit";
  const outOfOffice = state.draft.data?.eventType === "outOfOffice";
  const location = useLocation();
  const entered =
    typeof location.state === "object" && location.state !== null && "entered" in location.state;

  return (
    <DetailPanel
      title={panelTitle(outOfOffice, editing)}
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
