import { ArrowUpIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { cn } from "@forthepeople/ui/lib/utils";

import { ComposeHeader } from "@/app/compose/_components/compose-header";
import { DiscardButton } from "@/app/compose/_components/discard-button";
import type { SaveState } from "@/app/compose/_hooks/use-draft-saver";

const statusText: Record<SaveState, string> = {
  saved: "Saved",
  saving: "Saving…",
  retrying: "Not saved, retrying",
};

interface ComposerHeaderProps {
  status: SaveState;
  confirmDiscard: boolean;
  canSend: boolean;
  sending: boolean;
  onKeep: () => void;
  onDiscard: () => void;
  onSend: () => void;
}

export function ComposerHeader({
  status,
  confirmDiscard,
  canSend,
  sending,
  onKeep,
  onDiscard,
  onSend,
}: ComposerHeaderProps) {
  return (
    <ComposeHeader
      onDismiss={confirmDiscard ? onKeep : onDiscard}
      leading={<DiscardButton confirm={confirmDiscard} onKeep={onKeep} onDiscard={onDiscard} />}
      status={
        <span className={cn(status === "retrying" ? "text-destructive" : null)}>
          {statusText[status]}
        </span>
      }
      trailing={
        <Button size="icon-lg" aria-label="Send" disabled={!canSend || sending} onClick={onSend}>
          {sending ? <Spinner /> : <ArrowUpIcon strokeWidth={2.25} />}
        </Button>
      }
    />
  );
}
