import { CalEventEmbed } from "@/app/threads/_components/cal-event-embed";
import { CopyCodeBar } from "@/app/threads/_components/copy-code-bar";
import { UnsubscribeBar } from "@/app/threads/_components/unsubscribe-bar";
import { findCopyableCode, htmlText } from "@/lib/copyable-code";
import type { MessageBody, ThreadMessage } from "@/lib/types/api";

interface MessageBarsProps {
  message: ThreadMessage;
  body: MessageBody;
  mailboxId: string;
}

function messageCode(message: ThreadMessage, body: MessageBody) {
  const text = body.text ?? (body.html === null ? "" : htmlText(body.html));

  return findCopyableCode(message.subject, text);
}

export function MessageBars({ message, body, mailboxId }: MessageBarsProps) {
  const code = messageCode(message, body);

  return (
    <>
      {code === null ? null : <CopyCodeBar code={code} />}
      {body.calendarEvent === undefined ? null : (
        <CalEventEmbed event={body.calendarEvent} subject={message.subject} mailboxId={mailboxId} />
      )}
      {body.unsubscribe === undefined ? null : (
        <UnsubscribeBar messageId={message.id} option={body.unsubscribe} />
      )}
    </>
  );
}
