import { UsersIcon } from "lucide-react";
import { Navigate } from "react-router";

import { AddUserDialog } from "@forthepeople/platform/components/admin/add-user-dialog";
import {
  AllowedUserList,
  AllowedUserListSkeleton,
} from "@forthepeople/platform/components/admin/allowed-user-list";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useAllowedUsers } from "@forthepeople/platform/lib/queries/admin-users";
import { useMe } from "@forthepeople/platform/lib/queries/me";
import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { PanelPage } from "@forthepeople/ui/components/page";

function AdminPanel({ currentUserId }: { currentUserId: string }) {
  const { name, admin } = useAppConfig();
  const users = useAllowedUsers();

  return (
    <PanelPage
      title="Admin"
      backLabel="Settings"
      backTo="/settings"
      actions={<AddUserDialog />}
      query={users}
      skeleton={<AllowedUserListSkeleton />}
      errorTitle="Couldn’t load users"
      isEmpty={(items) => items.length === 0}
      empty={
        <EmptyState
          icon={<UsersIcon />}
          title="No users"
          description={`Add someone to let them sign in to ${name}.`}
          action={<AddUserDialog size="default" />}
        />
      }
    >
      {(items) => (
        <>
          {admin.section}
          <AllowedUserList
            users={items}
            currentUserId={currentUserId}
            hasMore={users.hasNextPage}
            loadingMore={users.isFetchingNextPage}
            onLoadMore={users.fetchNextPage}
          />
        </>
      )}
    </PanelPage>
  );
}

export function AdminPage() {
  const me = useMe();

  if (!me.isSuccess || !me.data.isAdmin) {
    return <Navigate to="/" replace />;
  }

  return <AdminPanel currentUserId={me.data.id} />;
}
