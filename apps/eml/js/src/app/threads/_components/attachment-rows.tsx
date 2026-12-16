import { DownloadIcon } from "lucide-react";

import {
  attachmentKind,
  attachmentKindIcons,
  attachmentSummary,
} from "@/app/threads/_components/attachment-kind";
import { AttachmentPreview } from "@/app/threads/_components/attachment-preview";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { Button } from "@/components/ui/button";
import { Dialog, DialogTrigger } from "@/components/ui/dialog";
import { attachmentHref, attachmentPreviewHref } from "@/lib/mail-folders";
import type { MessageAttachment } from "@/lib/types/api";

const thumbnailLimit = 2 * 1024 * 1024;

interface AttachmentRowProps {
  messageId: string;
  attachment: MessageAttachment;
}

function AttachmentThumbnail({ messageId, attachment }: AttachmentRowProps) {
  const kind = attachmentKind(attachment);
  const Icon = attachmentKindIcons[kind];
  const showImage = kind === "image" && attachment.sizeBytes <= thumbnailLimit;

  return (
    <span className="relative flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-fill">
      <Icon aria-hidden="true" className="size-5 text-muted-foreground" />
      {showImage ? (
        <img
          src={attachmentPreviewHref(messageId, attachment.id)}
          alt=""
          loading="lazy"
          onError={(event) => {
            event.currentTarget.hidden = true;
          }}
          className="absolute inset-0 size-full object-cover"
        />
      ) : null}
    </span>
  );
}

function AttachmentRow({ messageId, attachment }: AttachmentRowProps) {
  return (
    <ListRow className="gap-0 p-0 not-first:before:left-16">
      <Dialog>
        <DialogTrigger asChild>
          <button
            type="button"
            aria-label={`Preview ${attachment.filename}`}
            className="flex min-h-13 min-w-0 flex-1 items-center gap-3 py-2 pr-2 pl-4 text-left outline-none focus-visible:bg-fill active:bg-fill"
          >
            <AttachmentThumbnail messageId={messageId} attachment={attachment} />
            <ListRowLabel title={attachment.filename} subtitle={attachmentSummary(attachment)} />
          </button>
        </DialogTrigger>
        <AttachmentPreview messageId={messageId} attachment={attachment} />
      </Dialog>
      <Button asChild variant="ghost" size="icon" className="mr-2 text-muted-foreground">
        <a
          href={attachmentHref(messageId, attachment.id)}
          download={attachment.filename}
          aria-label={`Download ${attachment.filename}`}
        >
          <DownloadIcon />
        </a>
      </Button>
    </ListRow>
  );
}

interface AttachmentRowsProps {
  messageId: string;
  attachments: MessageAttachment[];
}

export function AttachmentRows({ messageId, attachments }: AttachmentRowsProps) {
  const files = attachments.filter((attachment) => !attachment.isInline);

  if (files.length === 0) {
    return null;
  }

  return (
    <ListSection label="Attachments">
      {files.map((attachment) => (
        <AttachmentRow key={attachment.id} messageId={messageId} attachment={attachment} />
      ))}
    </ListSection>
  );
}
