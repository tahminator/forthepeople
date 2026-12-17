import { ExternalLinkIcon } from "lucide-react";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "@/index.css";
import { EventCard } from "@/components/event-card/event-card";
import { RsvpControl } from "@/components/rsvp-control";
import { useEmbedSession } from "@/lib/hooks/use-embed-session";
import type { RsvpStatus } from "@/lib/types/api";

function EmbedApp() {
  const { boxRef, data, responding, onRespond } = useEmbedSession();

  if (data === null) {
    return null;
  }

  return (
    <div ref={boxRef} className="w-full">
      <EventCard
        event={data.event}
        calendar={data.calendar}
        accountEmail={data.accountEmail}
        showExternalLink={false}
        actions={
          data.canRespond ? (
            <RsvpControl
              value={data.event.selfStatus}
              note={data.event.attendees.find((attendee) => attendee.self)?.comment ?? ""}
              disabled={responding}
              onRespond={(status: RsvpStatus, comment: string) => {
                void onRespond(status, comment);
              }}
            />
          ) : null
        }
        footerAction={
          <a
            href={data.appUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex shrink-0 items-center gap-1 text-primary"
          >
            Open in cal
            <ExternalLinkIcon aria-hidden="true" className="size-3.5" />
          </a>
        }
      />
    </div>
  );
}

const container = document.querySelector("#embed-root");

if (container === null) {
  throw new Error("Missing #embed-root element");
}

createRoot(container).render(
  <StrictMode>
    <EmbedApp />
  </StrictMode>,
);
