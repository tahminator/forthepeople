import { LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { formatBytes } from "@forthepeople/ui/lib/file-size";

import { attachmentKind, attachmentKindIcons } from "@/app/threads/_components/attachment-kind";
import { attachmentTextLimit, useAttachmentText } from "@/lib/hooks/use-attachment-text";
import { attachmentHref } from "@/lib/mail-folders";
import type { MessageAttachment } from "@/lib/types/api";

export interface PreviewProps {
  messageId: string;
  attachment: MessageAttachment;
}

interface FallbackCardProps extends PreviewProps {
  note: string;
}

export const unavailableNote = "This file can't be previewed. Tap to download it.";

export function FallbackCard({ messageId, attachment, note }: FallbackCardProps) {
  const Icon = attachmentKindIcons[attachmentKind(attachment)];

  return (
    <a
      href={attachmentHref(messageId, attachment.id)}
      download={attachment.filename}
      className="flex flex-col items-center gap-3 rounded-2xl bg-fill px-6 py-10 text-center active:opacity-70"
    >
      <Icon aria-hidden="true" className="size-16 text-muted-foreground" strokeWidth={1.25} />
      <span className="type-subheadline text-muted-foreground">{note}</span>
    </a>
  );
}

export function TextPreview({ messageId, attachment }: PreviewProps) {
  const query = useAttachmentText(messageId, attachment.id);

  if (query.isPending) {
    return (
      <LoadingRegion label="Loading preview">
        <div className="flex flex-col gap-2.5 rounded-2xl bg-fill p-4">
          <Skeleton className="h-3.5 w-11/12" />
          <Skeleton className="h-3.5 w-3/4" />
          <Skeleton className="h-3.5 w-5/6" />
          <Skeleton className="h-3.5 w-2/3" />
          <Skeleton className="h-3.5 w-4/5" />
        </div>
      </LoadingRegion>
    );
  }

  if (query.isError || query.data === null) {
    return <FallbackCard messageId={messageId} attachment={attachment} note={unavailableNote} />;
  }

  if (query.data.text.length === 0) {
    return (
      <FallbackCard messageId={messageId} attachment={attachment} note="This file is empty." />
    );
  }

  return (
    <div className="flex min-h-0 min-w-0 flex-col gap-2">
      <pre className="max-h-[55dvh] overflow-auto rounded-2xl bg-fill p-4 font-mono type-footnote wrap-anywhere whitespace-pre-wrap select-text">
        {query.data.text}
      </pre>
      {query.data.truncated ? (
        <p className="px-1 type-footnote text-muted-foreground">
          Showing the first {formatBytes(attachmentTextLimit)}. Download the file to see the rest.
        </p>
      ) : null}
    </div>
  );
}
