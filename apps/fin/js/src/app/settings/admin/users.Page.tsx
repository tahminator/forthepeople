import { UsersIcon } from "lucide-react";
import { Navigate } from "react-router";

import { useMe } from "@forthepeople/platform/lib/queries/me";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { PanelPage } from "@forthepeople/ui/components/page";

import { UserList, UserListSkeleton } from "@/app/settings/admin/_components/user-list";
import { useUsers } from "@/lib/queries/users";

function UsersPanel() {
  const users = useUsers();

  return (
    <PanelPage
      title="Users"
      backLabel="Settings"
      backTo="/settings"
      query={users}
      skeleton={<UserListSkeleton />}
      errorTitle="Couldn’t load users"
      isEmpty={(items) => items.length === 0}
      empty={
        <EmptyState
          icon={<UsersIcon />}
          title="No users yet"
          description="People show up here after they first sign in to fin. Give them access in People and access."
        />
      }
    >
      {(items) => (
        <UserList
          users={items}
          hasMore={users.hasNextPage}
          loadingMore={users.isFetchingNextPage}
          onLoadMore={users.fetchNextPage}
        />
      )}
    </PanelPage>
  );
}

export function UsersPage() {
  const me = useMe();

  if (!me.isSuccess || !me.data.isAdmin) {
    return <Navigate to="/" replace />;
  }

  return <UsersPanel />;
}
