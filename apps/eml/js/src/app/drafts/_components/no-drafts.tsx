import { FileTextIcon } from "lucide-react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";

export function NoDrafts() {
  return (
    <EmptyState
      icon={<FileTextIcon />}
      title="No drafts"
      description="Messages you start but don’t send show up here."
    />
  );
}
