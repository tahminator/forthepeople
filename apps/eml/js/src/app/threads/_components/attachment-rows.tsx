import { DownloadIcon, PaperclipIcon } from "lucide-react";

import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { formatBytes } from "@/lib/format";
import { attachmentHref } from "@/lib/mail-folders";
import type { MessageAttachment } from "@/lib/types/api";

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
        <ListRow key={attachment.id} className="p-0 not-first:before:left-12">
          <a
            href={attachmentHref(messageId, attachment.id)}
            download={attachment.filename}
            className="flex min-h-13 w-full items-center gap-3 px-4 py-2 active:bg-fill"
          >
            <PaperclipIcon aria-hidden="true" className="size-5 shrink-0 text-muted-foreground" />
            <ListRowLabel
              title={attachment.filename}
              subtitle={formatBytes(attachment.sizeBytes)}
            />
            <DownloadIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          </a>
        </ListRow>
      ))}
    </ListSection>
  );
}
