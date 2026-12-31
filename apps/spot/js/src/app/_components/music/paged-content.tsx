import type { ReactNode } from "react";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import type { QueryState } from "@forthepeople/ui/components/query-content";

import { RowsSkeleton } from "@/app/_components/music/rows-skeleton";

export interface PagedQuery<Item> extends QueryState<{ items: Item[] }> {
  hasNextPage: boolean;
  isFetchingNextPage: boolean;
  fetchNextPage: () => Promise<unknown>;
}

interface PagedContentProps<Item> {
  label: string;
  header?: string;
  query: PagedQuery<Item>;
  first?: ReactNode;
  loadedCount?: number;
  icon: ReactNode;
  emptyTitle: string;
  emptyDescription: string;
  children: (item: Item) => ReactNode;
}

export function PagedContent<Item>({
  label,
  header,
  query,
  first,
  loadedCount,
  icon,
  emptyTitle,
  emptyDescription,
  children,
}: PagedContentProps<Item>) {
  return (
    <QueryContent
      query={query}
      skeleton={<RowsSkeleton header={header} leading="media" />}
      errorTitle={`Couldn’t load ${label.toLowerCase()}`}
      isEmpty={({ items }) => items.length === 0 && !query.hasNextPage}
      empty={<EmptyState icon={icon} title={emptyTitle} description={emptyDescription} />}
    >
      {({ items }) => (
        <PagedListSection
          label={label}
          header={header}
          hasMore={query.hasNextPage}
          loadingMore={query.isFetchingNextPage}
          onLoadMore={query.fetchNextPage}
          autoLoad
          loadedCount={loadedCount ?? items.length}
        >
          {first}
          {items.map((item) => children(item))}
        </PagedListSection>
      )}
    </QueryContent>
  );
}
