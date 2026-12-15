import { Outlet } from "react-router";

import { EmptyState } from "@/components/empty-state";
import { PageHeader } from "@/components/page-header";

export function HomePage() {
  return (
    <>
      <PageHeader title="Inbox" />
      <EmptyState
        title="No mailboxes yet"
        description="Adding Google and custom-domain mailboxes is coming next."
      />
      <Outlet />
    </>
  );
}
