import { SquareArrowOutUpRightIcon } from "lucide-react";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";

import { safeHttpUrl } from "@/components/event-card/event-format";
import type { Task } from "@/lib/types/api";

export function TaskLink({ task }: { task: Task }) {
  const link = safeHttpUrl(task.webViewLink);

  return link === null ? null : (
    <ListSection>
      <ListRow className="p-0">
        <a
          href={link.href}
          target="_blank"
          rel="noopener noreferrer"
          className="flex min-h-12 flex-1 items-center gap-3 px-4 type-body text-primary active:bg-fill"
        >
          <SquareArrowOutUpRightIcon aria-hidden="true" className="size-5 shrink-0" />
          Open in Google Tasks
        </a>
      </ListRow>
    </ListSection>
  );
}
