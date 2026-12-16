import type { DraftFormState } from "@/lib/draft-fields";
import type { EventDraft } from "@/lib/types/api";

export interface EditorState {
  draftId: string;
  form: DraftFormState;
  version: number;
  dirty: boolean;
  conflictOpen: boolean;
}

export function latestVersion(editor: EditorState, loaded: EventDraft): number {
  return Math.max(editor.version, loaded.version);
}
