import { CircleCheckIcon, CircleDashedIcon, CircleHelpIcon, CircleXIcon } from "lucide-react";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";

import { toChecks } from "@/lib/checks";
import type { Check } from "@/lib/checks";
import type { PlaybackSnapshot } from "@/lib/playback-test";

const icons = {
  passed: <CircleCheckIcon className="size-6 text-success" aria-label="Passed" />,
  failed: <CircleXIcon className="size-6 text-destructive" aria-label="Failed" />,
  pending: <CircleDashedIcon className="size-6 text-muted-foreground" aria-label="Not yet" />,
  unknown: <CircleHelpIcon className="size-6 text-muted-foreground" aria-label="Unknown" />,
} satisfies Record<Check["status"], unknown>;

export function CheckList({ snapshot }: { snapshot: PlaybackSnapshot }) {
  return (
    <ListSection
      header="Checks"
      footer="spot can’t tell whether sound reached your speakers, so listen for it."
    >
      {toChecks(snapshot).map(({ title, status, value }) => (
        <ListRow key={title} className="not-first:before:left-13">
          {icons[status]}
          <ListRowLabel title={title} />
          <span className="shrink-0 type-subheadline text-muted-foreground tabular-nums">
            {value}
          </span>
        </ListRow>
      ))}
    </ListSection>
  );
}
