import { UserRoundIcon } from "lucide-react";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { PagedListSection } from "@forthepeople/ui/components/paged-list-section";
import { Badge } from "@forthepeople/ui/components/ui/badge";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import { DeleteMemberButton } from "@/app/admin/_components/delete-member-button";
import { EditMemberDialog } from "@/app/admin/_components/edit-member-dialog";
import type { Me, Member } from "@/lib/types/api";

function MemberBadges({ member, isSelf }: { member: Member; isSelf: boolean }) {
  return (
    <div className="flex flex-wrap gap-1 pt-1">
      {isSelf ? <Badge variant="outline">You</Badge> : null}
      {member.isAdmin ? <Badge>Global admin</Badge> : null}
      {member.access.map((access) => (
        <Badge key={access.app} variant={access.isAdmin ? "default" : "secondary"}>
          {access.isAdmin ? `${access.app} admin` : access.app}
        </Badge>
      ))}
      {member.access.length === 0 && !member.isAdmin ? (
        <Badge variant="outline">No apps</Badge>
      ) : null}
    </div>
  );
}

function MemberRow({ me, member }: { me: Me; member: Member }) {
  const isSelf = member.id === me.id;

  return (
    <ListRow>
      <span className="flex size-8 shrink-0 items-center justify-center self-start rounded-full bg-muted text-muted-foreground">
        <UserRoundIcon className="size-4" />
      </span>
      <div className="min-w-0 flex-1">
        <ListRowLabel title={member.email} subtitle={member.name ?? "Hasn’t signed in yet"} />
        <MemberBadges member={member} isSelf={isSelf} />
      </div>
      <EditMemberDialog me={me} member={member} />
      {me.isAdmin && !isSelf ? <DeleteMemberButton member={member} /> : null}
    </ListRow>
  );
}

interface MemberListProps {
  me: Me;
  members: Member[];
  hasMore: boolean;
  loadingMore: boolean;
  onLoadMore: () => Promise<unknown>;
}

export function MemberList({ me, members, hasMore, loadingMore, onLoadMore }: MemberListProps) {
  return (
    <PagedListSection
      header={me.isAdmin ? "Everyone" : `People in ${me.manages.join(", ")}`}
      label="People"
      footer="Removing someone’s access to an app deletes everything that app keeps about them."
      hasMore={hasMore}
      loadingMore={loadingMore}
      onLoadMore={onLoadMore}
    >
      {members.map((member) => (
        <MemberRow key={member.id} me={me} member={member} />
      ))}
    </PagedListSection>
  );
}

export function MemberListSkeleton() {
  return (
    <ListSection header="People">
      {["w-40", "w-32", "w-44"].map((width) => (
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
