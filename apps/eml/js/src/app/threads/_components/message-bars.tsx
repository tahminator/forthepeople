import { CalEventEmbed } from "@/app/threads/_components/cal-event-embed";
import { CopyCodeBar } from "@/app/threads/_components/copy-code-bar";
import { PackageCard } from "@/app/threads/_components/package-card";
import { UnsubscribeBar } from "@/app/threads/_components/unsubscribe-bar";
import { findCopyableCode, htmlText } from "@/lib/copyable-code";
import { findPackages } from "@/lib/package-detection";
import type { MessageBody, ThreadMessage } from "@/lib/types/api";

interface MessageBarsProps {
  message: ThreadMessage;
  body: MessageBody;
  mailboxId: string;
}

function messageText(body: MessageBody): string {
  return body.text ?? (body.html === null ? "" : htmlText(body.html));
}

export function MessageBars({ message, body, mailboxId }: MessageBarsProps) {
  const text = messageText(body);
  const code = findCopyableCode(message.subject, text);
  const packages = findPackages({ subject: message.subject, text: body.text, html: body.html });

  return (
    <>
      {code === null ? null : <CopyCodeBar code={code} />}
      {packages.map((shipment) => (
        <PackageCard key={shipment.number} shipment={shipment} receivedAt={message.receivedAt} />
      ))}
      {body.calendarEvent === undefined ? null : (
        <CalEventEmbed event={body.calendarEvent} subject={message.subject} mailboxId={mailboxId} />
      )}
      {body.unsubscribe === undefined ? null : (
        <UnsubscribeBar messageId={message.id} option={body.unsubscribe} />
      )}
    </>
  );
}
