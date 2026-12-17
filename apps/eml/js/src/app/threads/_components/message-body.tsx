import { useState } from "react";

import { QueryContent } from "@forthepeople/ui/components/query-content";
import { LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { CalEventEmbed } from "@/app/threads/_components/cal-event-embed";
import { ImagesBar } from "@/app/threads/_components/images-bar";
import { UnsubscribeBar } from "@/app/threads/_components/unsubscribe-bar";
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
          {data.unsubscribe === undefined ? null : (
            <UnsubscribeBar messageId={message.id} option={data.unsubscribe} />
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
