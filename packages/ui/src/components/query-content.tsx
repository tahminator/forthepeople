import type { ReactNode } from "react";

import { ErrorState } from "@forthepeople/ui/components/error-state";

export interface QueryState<Data> {
  isPending: boolean;
  isError: boolean;
  error: unknown;
  data: Data | undefined;
  refetch: () => Promise<unknown>;
}

export interface QueryContentProps<Data> {
  query: QueryState<Data>;
  skeleton: ReactNode;
  errorTitle?: string | undefined;
  isEmpty?: ((data: Data) => boolean) | undefined;
  empty?: ReactNode;
  children: (data: Data) => ReactNode;
}

export function QueryContent<Data>({
  query,
  skeleton,
  errorTitle,
  isEmpty,
  empty,
  children,
}: QueryContentProps<Data>) {
  if (query.isPending) {
    return skeleton;
  }

  if (query.isError) {
    return <ErrorState title={errorTitle} error={query.error} onRetry={query.refetch} />;
  }

  if (query.data === undefined) {
    return skeleton;
  }

  if (isEmpty?.(query.data) === true) {
    return empty;
  }

  return children(query.data);
}
