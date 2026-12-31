import { HeartIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { cn } from "@forthepeople/ui/lib/utils";

import { useSaved, useSetSaved } from "@/lib/queries/library";

interface LikeButtonProps {
  uri: string;
  noun: string;
  className?: string;
}

export function LikeButton({ uri, noun, className }: LikeButtonProps) {
  const saved = useSaved(uri);
  const setSaved = useSetSaved();
  const isSaved = saved.data === true;

  return (
    <Button
      variant="ghost"
      size="icon-lg"
      className={cn("rounded-full", isSaved ? "text-chart-5" : "text-muted-foreground", className)}
      aria-label={isSaved ? `Remove ${noun} from library` : `Save ${noun} to library`}
      aria-pressed={isSaved}
      disabled={saved.data === undefined}
      onClick={() => {
        setSaved.mutate({ uri, saved: !isSaved });
      }}
    >
      <HeartIcon className={cn("size-6", isSaved && "fill-current")} />
    </Button>
  );
}
