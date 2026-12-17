import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";

export function PeriodStepper({ onStep }: { onStep: (direction: number) => void }) {
  return (
    <div className="hidden shrink-0 items-center gap-1 pb-1 [@media(hover:hover)_and_(pointer:fine)]:flex">
      <Button
        variant="ghost"
        size="icon"
        aria-label="Previous period"
        aria-keyshortcuts="ArrowLeft"
        onClick={() => {
          onStep(-1);
        }}
      >
        <ChevronLeftIcon />
      </Button>
      <Button
        variant="ghost"
        size="icon"
        aria-label="Next period"
        aria-keyshortcuts="ArrowRight"
        onClick={() => {
          onStep(1);
        }}
      >
        <ChevronRightIcon />
      </Button>
    </div>
  );
}
