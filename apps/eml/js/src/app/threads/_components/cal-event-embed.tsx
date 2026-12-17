import { useTextSize } from "@forthepeople/ui/components/text-size-provider";
import { useTheme } from "@forthepeople/ui/components/theme-provider";

import { CalendarEventCard } from "@/app/threads/_components/calendar-event-card";
import { useCalEmbed } from "@/lib/hooks/use-cal-embed";
import { useCalStatus } from "@/lib/queries/cal";
import type { CalendarEvent } from "@/lib/types/api";

interface CalEventEmbedProps {
  event: CalendarEvent;
  subject: string;
  mailboxId: string;
}

function MountedEmbed({
  calUrl,
  event,
  subject,
  mailboxId,
}: CalEventEmbedProps & { calUrl: string }) {
  const { resolved } = useTheme();
  const textSize = useTextSize();
  const [iframeRef, frame] = useCalEmbed({
    calUrl,
    icalUid: event.uid,
    start: event.start,
    mailboxId,
    theme: resolved,
    scale: textSize.preference,
  });

  const title = event.summary === "" ? subject : event.summary;

  return (
    <>
      {frame.ready ? null : <CalendarEventCard event={event} subject={subject} />}
      {!frame.failed && frame.src !== null ? (
        <iframe
          ref={iframeRef}
          src={frame.src}
          title={title === "" ? "Calendar event" : title}
          sandbox="allow-scripts allow-same-origin allow-popups allow-popups-to-escape-sandbox"
          className={frame.ready ? "w-full border-0" : "h-0 w-full overflow-hidden border-0"}
          style={frame.ready && frame.height > 0 ? { height: `${frame.height}px` } : undefined}
        />
      ) : null}
    </>
  );
}

export function CalEventEmbed({ event, subject, mailboxId }: CalEventEmbedProps) {
  const calStatus = useCalStatus();

  if (calStatus.data?.available === true && calStatus.data.connected && event.uid !== "") {
    return (
      <MountedEmbed
        calUrl={calStatus.data.calUrl}
        event={event}
        subject={subject}
        mailboxId={mailboxId}
      />
    );
  }

  return <CalendarEventCard event={event} subject={subject} />;
}
