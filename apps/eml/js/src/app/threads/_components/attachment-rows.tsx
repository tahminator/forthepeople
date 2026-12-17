import { DownloadIcon } from "lucide-react";

import { ListButtonRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Dialog, DialogTrigger } from "@forthepeople/ui/components/ui/dialog";

import {
  attachmentKind,
  attachmentKindIcons,
  attachmentSummary,
} from "@/app/threads/_components/attachment-kind";
import { AttachmentPreview } from "@/app/threads/_components/attachment-preview";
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
    <Dialog>
      <DialogTrigger asChild>
        <ListButtonRow
          aria-label={`Preview ${attachment.filename}`}
          leading={<AttachmentThumbnail messageId={messageId} attachment={attachment} />}
          title={attachment.filename}
          subtitle={attachmentSummary(attachment)}
          accessory={
            <Button asChild variant="ghost" size="icon" className="mr-1 text-muted-foreground">
              <a
                href={attachmentHref(messageId, attachment.id)}
                download={attachment.filename}
                aria-label={`Download ${attachment.filename}`}
              >
                <DownloadIcon />
              </a>
            </Button>
          }
        />
      </DialogTrigger>
      <AttachmentPreview messageId={messageId} attachment={attachment} />
    </Dialog>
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
