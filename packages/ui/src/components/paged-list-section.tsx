import type { ReactNode } from "react";

import { ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";
import { useOnVisible } from "@forthepeople/ui/lib/hooks/use-on-visible";

interface PagedListSectionProps {
  header?: ReactNode;
  footer?: ReactNode;
  label?: string | undefined;
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
  autoLoad?: boolean;
  loadedCount?: number;
  children: ReactNode;
}

export function LoadMoreRow({
  loading,
  autoLoad = false,
  onLoadMore,
}: {
  loading: boolean;
  autoLoad?: boolean;
  onLoadMore: () => Promise<unknown>;
}) {
  const sentinel = useOnVisible<HTMLLIElement>(() => {
    if (!loading) {
      void onLoadMore();
    }
  }, autoLoad);

  return (
    <li
      ref={sentinel}
      className="relative not-first:before:absolute not-first:before:top-0 not-first:before:right-0 not-first:before:left-4 not-first:before:h-px not-first:before:scale-y-50 not-first:before:bg-border"
    >
      <Button
        variant="ghost"
        className="min-h-13 w-full rounded-none font-normal"
        disabled={loading}
        onClick={() => {
          void onLoadMore();
        }}
      >
        {loading ? <Spinner /> : null}
        Load more
      </Button>
    </li>
  );
}

export function LoadMoreSection({
  loading,
  onLoadMore,
}: {
  loading: boolean;
  onLoadMore: () => Promise<unknown>;
}) {
  return (
    <ListSection>
      <LoadMoreRow loading={loading} onLoadMore={onLoadMore} />
    </ListSection>
  );
}

export function PagedListSection({
  header,
  footer,
  label,
  hasMore,
  loadingMore,
  onLoadMore,
  autoLoad = false,
  loadedCount = 0,
  children,
}: PagedListSectionProps) {
  return (
    <ListSection header={header} footer={footer} label={label}>
      {children}
      {hasMore ? (
        <LoadMoreRow
          key={loadedCount}
          loading={loadingMore}
          autoLoad={autoLoad}
          onLoadMore={onLoadMore}
        />
      ) : null}
    </ListSection>
  );
}
