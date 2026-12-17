import type { ReactNode } from "react";

import { DetailPanel } from "@forthepeople/ui/components/detail-panel";
import type { DetailPanelProps } from "@forthepeople/ui/components/detail-panel";
import { PageHeader } from "@forthepeople/ui/components/page-header";
import { QueryContent } from "@forthepeople/ui/components/query-content";
import type { QueryContentProps } from "@forthepeople/ui/components/query-content";

interface PageProps {
  title: string;
  actions?: ReactNode;
  children: ReactNode;
}

export function Page({ title, actions, children }: PageProps) {
  return (
    <>
      <PageHeader title={title} actions={actions} />
      {children}
    </>
  );
}

type PanelPageProps<Data> = Omit<DetailPanelProps, "children"> & QueryContentProps<Data>;

export function PanelPage<Data>({
  query,
  skeleton,
  errorTitle,
  isEmpty,
  empty,
  children,
  ...panel
}: PanelPageProps<Data>) {
  return (
    <DetailPanel {...panel}>
      <QueryContent
        query={query}
        skeleton={skeleton}
        errorTitle={errorTitle}
        isEmpty={isEmpty}
        empty={empty}
      >
        {children}
      </QueryContent>
    </DetailPanel>
  );
}
