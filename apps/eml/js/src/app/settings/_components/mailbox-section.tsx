import { ErrorState } from "@forthepeople/ui/components/error-state";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { LoadingRegion } from "@forthepeople/ui/components/skeletons";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";
import { cn } from "@forthepeople/ui/lib/utils";

import {
  AddMailboxRow,
  MailboxRow,
  MailboxRowLeading,
  mailboxRowClassName,
  ReorderMailboxRow,
} from "@/app/settings/_components/mailbox-rows";
import { useMailboxes, useMailboxReorder } from "@/lib/queries/mailboxes";
import type { MailboxList } from "@/lib/types/api";

const header = "Mailboxes";

const skeletonWidths = ["w-40", "w-32", "w-44"];

function MailboxSectionHeader({
  canReorder,
  reordering,
  onToggle,
}: {
  canReorder: boolean;
  reordering: boolean;
  onToggle: () => void;
}) {
  if (!canReorder) {
    return header;
  }

  return (
    <span className="flex items-center justify-between">
      <span>{header}</span>
      <button
        type="button"
        onClick={onToggle}
        className="relative py-0.5 type-footnote font-medium text-primary normal-case outline-none after:absolute after:-inset-x-2 after:-inset-y-2 focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-70"
      >
        {reordering ? "Done" : "Reorder"}
      </button>
    </span>
  );
}

function MailboxRows({ list }: { list: MailboxList }) {
  const reorder = useMailboxReorder(list.items);

  return (
    <ListSection
      header={
        <MailboxSectionHeader
          canReorder={list.items.length > 1}
          reordering={reorder.reordering}
          onToggle={reorder.toggle}
        />
      }
      footer={`${list.items.length} of ${list.limit} mailboxes. Removing one frees a slot.`}
    >
      {reorder.reordering ? (
        list.items.map((mailbox, index) => (
          <ReorderMailboxRow
            key={mailbox.id}
            mailbox={mailbox}
            index={index}
            total={list.items.length}
            drag={reorder.dragItem(mailbox.id)}
            onMove={reorder.move}
          />
        ))
      ) : (
        <>
          {list.items.map((mailbox) => (
            <MailboxRow key={mailbox.id} mailbox={mailbox} />
          ))}
          <AddMailboxRow atLimit={list.items.length >= list.limit} />
        </>
      )}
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
