import { ChevronDownIcon } from "lucide-react";
import { Fragment } from "react";

import { formatDateTime } from "@forthepeople/ui/lib/format";
import { cn } from "@forthepeople/ui/lib/utils";

import { SenderAvatar } from "@/components/sender-avatar";
import { formatMessageTime } from "@/lib/list-time";
import { addressLabel, formatAddresses } from "@/lib/recipients";
import type { ThreadMessage } from "@/lib/types/api";

function shortRecipients(message: ThreadMessage): string {
  const names = [...message.to, ...message.cc].map((address) =>
    address.name === "" ? address.email : (address.name.split(" ")[0] ?? address.name),
  );

  return names.length === 0 ? "undisclosed recipients" : names.join(", ");
}

function MessageDetails({ message }: { message: ThreadMessage }) {
  const rows = [
    { label: "From", value: formatAddresses([message.from]) },
    {
      label: "To",
      value: message.to.length > 0 ? formatAddresses(message.to) : "Undisclosed recipients",
    },
    ...(message.cc.length > 0 ? [{ label: "Cc", value: formatAddresses(message.cc) }] : []),
    ...(message.replyTo.length > 0
      ? [{ label: "Reply-To", value: formatAddresses(message.replyTo) }]
      : []),
    { label: "Date", value: formatDateTime(message.receivedAt) },
  ];

  return (
    <dl className="grid animate-in grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1 rounded-xl bg-fill/50 px-3 py-2 type-footnote duration-150 fade-in">
      {rows.map((row) => (
        <Fragment key={row.label}>
          <dt className="text-muted-foreground">{row.label}</dt>
          <dd className="break-words">{row.value}</dd>
        </Fragment>
      ))}
    </dl>
  );
}

interface MessageHeaderProps {
  message: ThreadMessage;
  now: number;
  details: boolean;
  onToggleDetails: () => void;
}

export function MessageHeader({ message, now, details, onToggleDetails }: MessageHeaderProps) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex items-start gap-3">
        <SenderAvatar address={message.from} />
        <div className="flex min-w-0 flex-1 flex-col">
          <div className="flex items-baseline justify-between gap-3">
            <span className="min-w-0 truncate type-headline">{addressLabel(message.from)}</span>
            <time
              dateTime={message.receivedAt}
              title={formatDateTime(message.receivedAt)}
              className="shrink-0 type-footnote text-muted-foreground tabular-nums"
            >
              {formatMessageTime(message.receivedAt, now)}
            </time>
          </div>
          <button
            type="button"
            aria-expanded={details}
            onClick={onToggleDetails}
            className="flex min-w-0 items-center gap-0.5 self-start type-footnote text-muted-foreground active:opacity-70"
          >
            <span className="min-w-0 truncate">to {shortRecipients(message)}</span>
            <ChevronDownIcon
              aria-hidden="true"
              className={cn("size-3.5 shrink-0 transition-transform", details && "rotate-180")}
            />
            <span className="sr-only">{details ? "Hide details" : "Show details"}</span>
          </button>
        </div>
      </div>
      {details ? <MessageDetails message={message} /> : null}
    </div>
  );
}

export function CollapsedSummary({ message, now }: { message: ThreadMessage; now: number }) {
  return (
    <span className="flex items-center gap-3">
      <SenderAvatar address={message.from} className="size-8" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="flex items-baseline justify-between gap-3">
          <span className="truncate type-headline">{addressLabel(message.from)}</span>
          <span className="shrink-0 type-footnote text-muted-foreground tabular-nums">
            {formatMessageTime(message.receivedAt, now)}
          </span>
        </span>
        <span className="truncate type-subheadline text-muted-foreground">{message.snippet}</span>
      </span>
    </span>
  );
}
