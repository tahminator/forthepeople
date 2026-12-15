import { ArrowUpIcon } from "lucide-react";

import { ComposeHeader } from "@/app/compose/_components/compose-header";
import { DiscardButton } from "@/app/compose/_components/discard-button";
import type { SaveState } from "@/app/compose/_hooks/use-draft-saver";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

const statusText: Record<SaveState, string> = {
  saved: "Saved",
  saving: "Saving…",
  retrying: "Not saved, retrying",
};

interface ComposerHeaderProps {
  status: SaveState;
  confirmDiscard: boolean;
  canSend: boolean;
  onKeep: () => void;
  onDiscard: () => void;
  onSend: () => void;
}

export function ComposerHeader({
  status,
  confirmDiscard,
  canSend,
  onKeep,
  onDiscard,
  onSend,
}: ComposerHeaderProps) {
  return (
    <ComposeHeader
      leading={<DiscardButton confirm={confirmDiscard} onKeep={onKeep} onDiscard={onDiscard} />}
      status={
        <span className={cn(status === "retrying" ? "text-destructive" : null)}>
          {statusText[status]}
        </span>
      }
      trailing={
        <Button size="icon-lg" aria-label="Send" disabled={!canSend} onClick={onSend}>
          <ArrowUpIcon strokeWidth={2.25} />
        </Button>
      }
    />
  );
}
