import { useState } from "react";

import { AttachmentList } from "@/app/compose/_components/attachment-list";
import { ComposeFields } from "@/app/compose/_components/compose-fields";
import { ComposerHeader } from "@/app/compose/_components/composer-header";
import { ConflictDialog } from "@/app/compose/_components/conflict-dialog";
import { useAttachments } from "@/app/compose/_hooks/use-attachments";
import { useComposerActions } from "@/app/compose/_hooks/use-composer-actions";
import { useDraftEditor } from "@/app/compose/_hooks/use-draft-editor";
import { ComposeEditor } from "@/components/compose-editor";
import type { Draft } from "@/lib/types/api";

export function Composer({ draft }: { draft: Draft }) {
  const editor = useDraftEditor(draft);
  const attachments = useAttachments(draft.id);
  const actions = useComposerActions(draft.id, editor);
  const [ccToggled, setCcToggled] = useState(false);
  const { fields } = editor;

  const canSend =
    [...fields.to, ...fields.cc, ...fields.bcc].some((recipient) => recipient.valid) &&
    !attachments.uploading;

  return (
    <>
      <ComposerHeader
        status={editor.status}
        confirmDiscard={editor.hasContent(draft.attachments.length)}
        canSend={canSend}
        sending={actions.sending}
        onKeep={() => {
          void actions.keep();
        }}
        onDiscard={actions.discard}
        onSend={() => {
          void actions.send();
        }}
      />
      <div className="mx-auto flex w-full max-w-2xl flex-col gap-4 px-4 pt-1 pb-[calc(env(safe-area-inset-bottom)+6.5rem)]">
        <ComposeFields
          fields={fields}
          seed={editor.seed}
          ccOpen={ccToggled || fields.cc.length > 0 || fields.bcc.length > 0}
          onToggleCc={() => {
            setCcToggled(true);
          }}
          onChange={editor.setFields}
        />
        <ComposeEditor
          key={editor.seed}
          initialHtml={editor.seedHtml}
          signature={editor.signature}
          onChange={editor.setFields}
        />
        <AttachmentList
          attachments={draft.attachments}
          uploads={attachments.uploads}
          onAdd={attachments.addFiles}
          onRemove={attachments.remove}
          onDismiss={attachments.dismiss}
        />
      </div>
      <ConflictDialog
        open={editor.conflict}
        onKeepMine={() => {
          void editor.keepMine();
        }}
        onLoadTheirs={() => {
          void editor.loadTheirs();
        }}
      />
    </>
  );
}
