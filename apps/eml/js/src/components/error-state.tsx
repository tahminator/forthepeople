import { CircleAlertIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { errorMessage } from "@/lib/errors";

interface ErrorStateProps {
  title?: string;
  error: unknown;
  onRetry: () => Promise<unknown>;
}

export function ErrorState({ title = "Couldn’t load this", error, onRetry }: ErrorStateProps) {
  return (
    <Empty>
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <CircleAlertIcon className="text-destructive" />
        </EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        <EmptyDescription>{errorMessage(error)}</EmptyDescription>
      </EmptyHeader>
      <EmptyContent>
        <Button
          variant="outline"
          onClick={() => {
            void onRetry();
          }}
        >
          Try again
        </Button>
      </EmptyContent>
    </Empty>
  );
}
