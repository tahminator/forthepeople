import { SearchXIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";

export function NoMatches({ title = "No matching songs" }: { title?: string }) {
  return (
    <EmptyState
      icon={<SearchXIcon />}
      title={title}
      description="Check the spelling or try fewer words."
    />
  );
}
