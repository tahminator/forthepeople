import { DownloadIcon, FileMusicIcon } from "lucide-react";
import { useState } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import {
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@forthepeople/ui/components/ui/dialog";

import {
  FallbackCard,
  TextPreview,
  unavailableNote,
} from "@/app/threads/_components/attachment-fallback";
import type { PreviewProps } from "@/app/threads/_components/attachment-fallback";
import {
  attachmentKind,
  attachmentKindIcons,
  attachmentSummary,
} from "@/app/threads/_components/attachment-kind";
import type { AttachmentKind } from "@/app/threads/_components/attachment-kind";
import { attachmentHref, attachmentPreviewHref } from "@/lib/mail-folders";

const noPreviewNote = "There's no preview for this kind of file. Tap to download it.";

function PreviewBody({ messageId, attachment, kind }: PreviewProps & { kind: AttachmentKind }) {
  const [failed, setFailed] = useState(false);
  const previewHref = attachmentPreviewHref(messageId, attachment.id);
  const fail = () => {
    setFailed(true);
  };

  if (failed || kind === "file") {
    return (
      <FallbackCard
        messageId={messageId}
        attachment={attachment}
        note={failed ? unavailableNote : noPreviewNote}
      />
    );
  }

  if (kind === "text") {
    return <TextPreview messageId={messageId} attachment={attachment} />;
  }

  if (kind === "image") {
    return (
      <a
        href={attachmentHref(messageId, attachment.id)}
        download={attachment.filename}
        className="flex justify-center overflow-hidden rounded-2xl bg-fill"
      >
        <img
          src={previewHref}
          alt={attachment.filename}
          onError={fail}
          className="max-h-[60dvh] max-w-full object-contain"
        />
      </a>
    );
  }

  if (kind === "pdf") {
    return (
      <object
        data={previewHref}
        type="application/pdf"
        aria-label={attachment.filename}
        className="h-[60dvh] w-full rounded-2xl bg-fill"
      >
        <FallbackCard messageId={messageId} attachment={attachment} note={unavailableNote} />
      </object>
    );
  }

  if (kind === "video") {
    return (
      <video
        src={previewHref}
        controls
        playsInline
        preload="metadata"
        onError={fail}
        className="max-h-[60dvh] w-full rounded-2xl bg-black"
      />
    );
  }

  return (
    <div className="flex flex-col items-center gap-6 rounded-2xl bg-fill px-4 py-8">
      <FileMusicIcon
        aria-hidden="true"
        className="size-16 text-muted-foreground"
        strokeWidth={1.25}
      />
      <audio src={previewHref} controls preload="metadata" onError={fail} className="w-full" />
    </div>
  );
}

export function AttachmentPreview({ messageId, attachment }: PreviewProps) {
  const kind = attachmentKind(attachment);
  const Icon = attachmentKindIcons[kind];

  return (
    <DialogContent className="top-auto bottom-[max(env(safe-area-inset-bottom),0.5rem)] max-h-[92dvh] translate-y-0 gap-4 p-4 sm:max-w-lg data-open:zoom-in-100 data-open:slide-in-from-bottom-8 data-closed:zoom-out-100 data-closed:slide-out-to-bottom-8">
      <DialogHeader className="flex-row items-center gap-3 pr-10">
        <Icon aria-hidden="true" className="size-8 shrink-0 text-primary" strokeWidth={1.5} />
        <div className="flex min-w-0 flex-col gap-0.5">
          <DialogTitle className="truncate pr-0">{attachment.filename}</DialogTitle>
          <DialogDescription>{attachmentSummary(attachment)}</DialogDescription>
        </div>
      </DialogHeader>
      <PreviewBody messageId={messageId} attachment={attachment} kind={kind} />
      <DialogFooter className="pt-0">
        <Button asChild size="lg" className="w-full">
          <a href={attachmentHref(messageId, attachment.id)} download={attachment.filename}>
            <DownloadIcon aria-hidden="true" />
            Download
          </a>
        </Button>
      </DialogFooter>
    </DialogContent>
  );
}
