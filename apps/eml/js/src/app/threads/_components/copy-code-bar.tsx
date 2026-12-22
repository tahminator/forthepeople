import { Check, Copy, KeyRound } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { useCopy } from "@forthepeople/ui/lib/hooks/use-copy";

import type { CopyableCode } from "@/lib/copyable-code";

const labels: Record<CopyableCode["kind"], string> = {
  code: "Code",
  password: "Password",
};

export function CopyCodeBar({ code }: { code: CopyableCode }) {
  const label = labels[code.kind];
  const clipboard = useCopy(
    code.value,
    `Couldn’t copy. Select the ${label.toLowerCase()} instead.`,
  );

  return (
    <div className="flex min-h-12 items-center gap-2 rounded-2xl bg-secondary py-2 pr-2 pl-3">
      <KeyRound aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
      <div className="flex min-w-0 flex-1 flex-col">
        <span className="type-caption1 text-muted-foreground">{label}</span>
        <span className="truncate font-mono type-headline tracking-wider select-all">
          {code.value}
        </span>
      </div>
      <Button
        size="sm"
        variant="secondary"
        className="bg-background"
        aria-label={`Copy ${label.toLowerCase()}`}
        onClick={() => {
          void clipboard.copy();
        }}
      >
        {clipboard.copied ? <Check aria-hidden="true" /> : <Copy aria-hidden="true" />}
        {clipboard.copied ? "Copied" : "Copy"}
      </Button>
    </div>
  );
}
