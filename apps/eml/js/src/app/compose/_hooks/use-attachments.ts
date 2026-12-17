import { useState } from "react";

import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useAddDraftAttachment, useRemoveDraftAttachment } from "@/lib/queries/drafts";

export interface Upload {
  id: number;
  name: string;
  error: string | null;
}

export function useAttachments(draftId: string) {
  const add = useAddDraftAttachment(draftId);
  const remove = useRemoveDraftAttachment();
  const [uploads, setUploads] = useState<Upload[]>([]);

  const finish = (id: number) => {
    setUploads((current) => current.filter((upload) => upload.id !== id));
  };

  const upload = async (file: File, id: number) => {
    try {
      await add.mutateAsync(file);

      finish(id);
    } catch (error) {
      setUploads((current) =>
        current.map((entry) =>
          entry.id === id ? { ...entry, error: errorMessage(error) } : entry,
        ),
      );
    }
  };

  return {
    uploads,
    uploading: uploads.some((entry) => entry.error === null),
    addFiles: (files: File[]) => {
      const stamp = Date.now();

      setUploads((current) => [
        ...current,
        ...files.map((file, index) => ({ id: stamp + index, name: file.name, error: null })),
      ]);

      files.forEach((file, index) => {
        void upload(file, stamp + index);
      });
    },
    dismiss: finish,
    remove: (attachmentId: string) => {
      remove.mutate({ params: { path: { draftId, attachmentId } } });
    },
    removing: remove.isPending,
  };
}
