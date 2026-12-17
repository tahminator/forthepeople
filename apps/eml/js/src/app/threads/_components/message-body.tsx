import { ImageIcon } from "lucide-react";
import { useState } from "react";

import { QueryContent } from "@forthepeople/ui/components/query-content";
import { LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { CalEventEmbed } from "@/app/threads/_components/cal-event-embed";
import { MessageFrame } from "@/components/message-frame";
import { useAllowImages, useMessageBody } from "@/lib/queries/threads";
import type { MessageBody as MessageBodyData, ThreadMessage } from "@/lib/types/api";

function BodySkeleton() {
  return (
    <LoadingRegion label="Loading message">
      <div className="flex flex-col gap-2">
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-11/12" />
        <Skeleton className="h-4 w-2/3" />
      </div>
    </LoadingRegion>
  );
}

interface ImagesBarProps {
  pending: boolean;
  onLoad: () => void;
  onAlways: () => void;
}

function ImagesBar({ pending, onLoad, onAlways }: ImagesBarProps) {
  return (
    <div className="flex flex-col gap-2 rounded-2xl bg-secondary p-3 type-footnote">
      <div className="flex items-center gap-2 text-muted-foreground">
        <ImageIcon aria-hidden="true" className="size-4 shrink-0" />
        <span>Images are hidden to protect your privacy.</span>
      </div>
      <div className="flex gap-2">
        <Button size="sm" variant="secondary" disabled={pending} onClick={onLoad}>
          Load
        </Button>
        <Button size="sm" variant="ghost" disabled={pending} onClick={onAlways}>
          Always for this sender
        </Button>
      </div>
    </div>
  );
}

function LoadedBody({ message, body }: { message: ThreadMessage; body: MessageBodyData }) {
  return (
    <MessageFrame html={body.html} text={body.text} title={`Message from ${message.from.email}`} />
  );
}

export function MessageBody({ message, mailboxId }: { message: ThreadMessage; mailboxId: string }) {
  const [images, setImages] = useState(false);
  const body = useMessageBody(message.id, images);
  const allow = useAllowImages();

  return (
    <QueryContent query={body} skeleton={<BodySkeleton />}>
      {(data) => (
        <div className="flex flex-col gap-3">
          {data.calendarEvent === undefined ? null : (
            <CalEventEmbed
              event={data.calendarEvent}
              subject={message.subject}
              mailboxId={mailboxId}
            />
          )}
          {data.hasRemoteImages && !data.imagesAllowed ? (
            <ImagesBar
              pending={allow.isPending || body.isFetching}
              onLoad={() => {
                setImages(true);
              }}
              onAlways={() => {
                allow.mutate({ body: { email: message.from.email } });
              }}
            />
          ) : null}
          <LoadedBody message={message} body={data} />
        </div>
      )}
    </QueryContent>
  );
}
