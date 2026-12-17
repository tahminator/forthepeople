import { PaperclipIcon, XIcon } from "lucide-react";
import { useRef } from "react";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { formatBytes } from "@forthepeople/ui/lib/file-size";

import type { Upload } from "@/app/compose/_hooks/use-attachments";
import type { DraftAttachment } from "@/lib/types/api";

interface AttachmentListProps {
  attachments: DraftAttachment[];
  uploads: Upload[];
  onAdd: (files: File[]) => void;
  onRemove: (attachmentId: string) => void;
  onDismiss: (uploadId: number) => void;
}

function AttachmentRows({
  attachments,
  uploads,
  onRemove,
  onDismiss,
}: Omit<AttachmentListProps, "onAdd">) {
  return (
    <ListSection label="Attachments">
      {attachments.map((attachment) => (
        <ListRow key={attachment.id} className="not-first:before:left-4">
          <ListRowLabel title={attachment.filename} subtitle={formatBytes(attachment.sizeBytes)} />
          <Button
            variant="ghost"
            size="icon"
            aria-label={`Remove ${attachment.filename}`}
            className="text-muted-foreground"
            onClick={() => {
              onRemove(attachment.id);
            }}
          >
            <XIcon />
          </Button>
        </ListRow>
      ))}
      {uploads.map((upload) => (
        <ListRow key={upload.id} className="not-first:before:left-4">
          {upload.error === null ? (
            <output className="flex min-w-0 flex-1 flex-col gap-1.5">
              <div className="truncate type-body">{upload.name}</div>
              <Skeleton className="h-3 w-24" />
              <span className="sr-only">Uploading</span>
            </output>
          ) : (
            <>
              <ListRowLabel
                title={upload.name}
                subtitle={
                  <span className="whitespace-normal text-destructive">{upload.error}</span>
                }
              />
              <Button
                variant="ghost"
                size="icon"
                aria-label={`Dismiss ${upload.name}`}
                className="text-muted-foreground"
                onClick={() => {
                  onDismiss(upload.id);
                }}
              >
                <XIcon />
              </Button>
            </>
          )}
        </ListRow>
      ))}
    </ListSection>
  );
}

export function AttachmentList({
  attachments,
  uploads,
  onAdd,
  onRemove,
  onDismiss,
}: AttachmentListProps) {
  const inputRef = useRef<HTMLInputElement>(null);

  return (
    <div className="flex flex-col gap-3">
      {attachments.length + uploads.length === 0 ? null : (
        <AttachmentRows
          attachments={attachments}
          uploads={uploads}
          onRemove={onRemove}
          onDismiss={onDismiss}
        />
      )}
      <input
        ref={inputRef}
        type="file"
        multiple
        hidden
        aria-label="Choose files to attach"
        onChange={(event) => {
          onAdd([...(event.target.files ?? [])]);
          event.target.value = "";
        }}
      />
      <div>
        <Button
          type="button"
          variant="secondary"
          aria-label="Attach files"
          className="h-10 rounded-full bg-card px-4 text-foreground hover:bg-card/80"
          onClick={() => {
            inputRef.current?.click();
          }}
        >
          <PaperclipIcon />
          Attach
        </Button>
      </div>
    </div>
  );
}
