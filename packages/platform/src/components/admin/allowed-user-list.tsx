import { CheckIcon, UserRoundIcon } from "lucide-react";

import { DeleteUserButton } from "@forthepeople/platform/components/admin/delete-user-button";
import { EditUserDialog } from "@forthepeople/platform/components/admin/edit-user-dialog";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import type { AllowedUser } from "@forthepeople/platform/lib/types/api";
import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { Badge } from "@forthepeople/ui/components/ui/badge";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

function UserBadges({ user, isSelf }: { user: AllowedUser; isSelf: boolean }) {
  const { admin } = useAppConfig();

  return (
    <div className="flex flex-wrap gap-1 pt-1">
      {isSelf ? <Badge variant="outline">You</Badge> : null}
      {user.isAdmin ? <Badge>Admin</Badge> : null}
      {user.signedIn ? <Badge variant="secondary">Signed in</Badge> : null}
      {user.termsAccepted ? (
        <Badge variant="secondary">
          <CheckIcon />
          Terms
        </Badge>
      ) : null}
      {admin.userBadges?.(user)}
    </div>
  );
}

function AllowedUserRow({ user, isSelf }: { user: AllowedUser; isSelf: boolean }) {
  return (
    <ListRow>
      <span className="flex size-8 shrink-0 items-center justify-center self-start rounded-full bg-muted text-muted-foreground">
        <UserRoundIcon className="size-4" />
      </span>
      <div className="min-w-0 flex-1">
        <ListRowLabel title={user.email} subtitle={user.name ?? "Hasn’t signed in yet"} />
        <UserBadges user={user} isSelf={isSelf} />
      </div>
      <EditUserDialog user={user} isSelf={isSelf} />
      {isSelf ? null : <DeleteUserButton user={user} />}
    </ListRow>
  );
}

interface AllowedUserListProps {
  users: AllowedUser[];
  currentUserId: string;
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
}

export function AllowedUserList({
  users,
  currentUserId,
  hasMore,
  loadingMore,
  onLoadMore,
}: AllowedUserListProps) {
  return (
    <PagedListSection
      header="Allowed users"
      label="Allowed users"
      hasMore={hasMore}
      loadingMore={loadingMore}
      onLoadMore={onLoadMore}
    >
      {users.map((user) => (
        <AllowedUserRow key={user.id} user={user} isSelf={user.id === currentUserId} />
      ))}
    </PagedListSection>
  );
}

export function AllowedUserListSkeleton() {
  return (
    <ListSection header="Allowed users">
      <ListRow>
        <Skeleton className="size-8 rounded-full" />
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <Skeleton className="h-4 w-40" />
          <Skeleton className="h-3 w-24" />
        </div>
      </ListRow>
      <ListRow>
        <Skeleton className="size-8 rounded-full" />
        <div className="flex min-w-0 flex-1 flex-col gap-1.5">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="h-3 w-20" />
        </div>
      </ListRow>
    </ListSection>
  );
}
