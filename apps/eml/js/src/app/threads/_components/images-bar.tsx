import { ImageIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";

interface ImagesBarProps {
  pending: boolean;
  onLoad: () => void;
  onAlways: () => void;
}

export function ImagesBar({ pending, onLoad, onAlways }: ImagesBarProps) {
  return (
    <div className="flex flex-col gap-2 rounded-2xl bg-secondary p-3 type-footnote">
      <div className="flex items-center gap-2 text-muted-foreground">
        <ImageIcon aria-hidden="true" className="size-4 shrink-0" />
        <span>Images are hidden to protect your privacy.</span>
      </div>
      <div className="flex gap-2">
        <Button size="sm" variant="secondary" disabled={pending} onClick={onLoad}>
          Load
        </Button>
        <Button size="sm" variant="ghost" disabled={pending} onClick={onAlways}>
          Always for this sender
        </Button>
      </div>
    </div>
  );
}
