import { CheckIcon, UserRoundIcon } from "lucide-react";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { Badge } from "@forthepeople/ui/components/ui/badge";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { EditConnectionsDialog } from "@/app/settings/admin/_components/edit-connections-dialog";
import { connectionLimit } from "@/lib/connection-limit";
import type { AllowedUser } from "@/lib/types/api";

function UserBadges({ user }: { user: AllowedUser }) {
  return (
    <div className="flex flex-wrap gap-1 pt-1">
      {user.isAdmin ? <Badge>Admin</Badge> : null}
      {user.plaidConfigured ? (
        <Badge variant="secondary">
          <CheckIcon />
          Plaid
        </Badge>
      ) : null}
      {user.alpacaConfigured ? (
        <Badge variant="secondary">
          <CheckIcon />
          Alpaca
        </Badge>
      ) : null}
      <Badge variant={user.connectionsLinked >= connectionLimit ? "destructive" : "outline"}>
        {user.connectionsLinked} of {connectionLimit} connections
      </Badge>
    </div>
  );
}

interface UserListProps {
  users: AllowedUser[];
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
}

export function UserList({ users, hasMore, loadingMore, onLoadMore }: UserListProps) {
  return (
    <PagedListSection
      header="Users"
      label="Users"
      footer="Give people access, make them admins or remove them in People and access."
      hasMore={hasMore}
      loadingMore={loadingMore}
      onLoadMore={onLoadMore}
    >
      {users.map((user) => (
        <ListRow key={user.id}>
          <span className="flex size-8 shrink-0 items-center justify-center self-start rounded-full bg-muted text-muted-foreground">
            <UserRoundIcon className="size-4" />
          </span>
          <div className="min-w-0 flex-1">
            <ListRowLabel title={user.email} subtitle={user.name ?? undefined} />
            <UserBadges user={user} />
          </div>
          <EditConnectionsDialog user={user} />
        </ListRow>
      ))}
    </PagedListSection>
  );
}

export function UserListSkeleton() {
  return (
    <ListSection header="Users">
      {["w-40", "w-32"].map((width) => (
        <ListRow key={width}>
          <Skeleton className="size-8 rounded-full" />
          <div className="flex min-w-0 flex-1 flex-col gap-1.5">
            <Skeleton className={`h-4 ${width}`} />
            <Skeleton className="h-3 w-24" />
          </div>
        </ListRow>
      ))}
    </ListSection>
  );
}
