import {
  AddMailboxRow,
  MailboxRow,
  MailboxRowLeading,
  mailboxRowClassName,
} from "@/app/settings/_components/mailbox-rows";
import { ErrorState } from "@/components/error-state";
import { ListRow, ListSection } from "@/components/list-section";
import { LoadingRegion } from "@/components/skeletons";
import { Skeleton } from "@/components/ui/skeleton";
import { useMailboxes } from "@/lib/queries/mailboxes";
import type { MailboxList } from "@/lib/types/api";
import { cn } from "@/lib/utils";

const header = "Mailboxes";

const skeletonWidths = ["w-40", "w-32", "w-44"];

function MailboxRows({ list }: { list: MailboxList }) {
  return (
    <ListSection
      header={header}
      footer={`${list.items.length} of ${list.limit} mailboxes. Removing one frees a slot.`}
    >
      {list.items.map((mailbox) => (
        <MailboxRow key={mailbox.id} mailbox={mailbox} />
      ))}
      <AddMailboxRow atLimit={list.items.length >= list.limit} />
    </ListSection>
  );
}

function MailboxSectionSkeleton() {
  return (
    <LoadingRegion label="Loading mailboxes">
      <ListSection header={header}>
        {skeletonWidths.map((width) => (
          <ListRow key={width} className={mailboxRowClassName}>
            <MailboxRowLeading>
              <Skeleton className="size-3 rounded-full" />
            </MailboxRowLeading>
            <Skeleton className={cn("h-4", width)} />
          </ListRow>
        ))}
      </ListSection>
    </LoadingRegion>
  );
}

export function MailboxSection() {
  const mailboxes = useMailboxes();

  if (mailboxes.isPending) {
    return <MailboxSectionSkeleton />;
  }

  if (mailboxes.isError) {
    return (
      <ListSection header={header}>
        <li>
          <ErrorState
            title="Couldn’t load your mailboxes"
            error={mailboxes.error}
            onRetry={mailboxes.refetch}
          />
        </li>
      </ListSection>
    );
  }

  return <MailboxRows list={mailboxes.data} />;
}
