import { CircleCheck, ExternalLink, MailMinus } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";

import { useUnsubscribe } from "@/lib/queries/threads";
import type { UnsubscribeOption, UnsubscribeResult } from "@/lib/types/api";

function doneLabel(result: UnsubscribeResult) {
  return result.method === "email" ? "Unsubscribe email sent" : "Unsubscribed";
}

function SenderPageLink({ url, label }: { url: string; label: string }) {
  return (
    <Button size="sm" variant="secondary" className="bg-background" asChild>
      <a href={url} target="_blank" rel="noopener noreferrer">
        {label}
        <ExternalLink aria-hidden="true" />
      </a>
    </Button>
  );
}

export function UnsubscribeBar({
  messageId,
  option,
}: {
  messageId: string;
  option: UnsubscribeOption;
}) {
  const unsubscribe = useUnsubscribe(messageId, option);
  const { result } = unsubscribe;

  if (result?.completed === true) {
    return (
      <output className="flex min-h-12 items-center gap-2 rounded-2xl bg-secondary px-3 py-2 type-footnote text-muted-foreground">
        <CircleCheck aria-hidden="true" className="size-4 shrink-0 text-success" />
        <span>{doneLabel(result)}</span>
      </output>
    );
  }

  const pageURL = result?.url ?? option.url;

  return (
    <div className="flex min-h-12 items-center gap-2 rounded-2xl bg-secondary py-2 pr-2 pl-3 type-footnote">
      <MailMinus aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
      <span className="min-w-0 flex-1 text-muted-foreground">
        {result?.url === undefined ? "Mailing list" : "Finish on their site"}
      </span>
      {pageURL === undefined ? (
        <Button
          size="sm"
          variant="secondary"
          className="bg-background"
          disabled={unsubscribe.pending}
          onClick={unsubscribe.unsubscribe}
        >
          Unsubscribe
        </Button>
      ) : (
        <SenderPageLink url={pageURL} label="Unsubscribe" />
      )}
    </div>
  );
}
