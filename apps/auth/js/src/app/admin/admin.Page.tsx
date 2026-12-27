import { UsersIcon } from "lucide-react";
import { Navigate } from "react-router";

import { EmptyState } from "@forthepeople/ui/components/empty-state";
import { QueryContent } from "@forthepeople/ui/components/query-content";

import { AddMemberDialog } from "@/app/admin/_components/add-member-dialog";
import { MemberList, MemberListSkeleton } from "@/app/admin/_components/member-list";
import { Screen } from "@/components/screen";
import { useMe } from "@/lib/queries/me";
import { useMembers } from "@/lib/queries/members";
import type { Me } from "@/lib/types/api";

function People({ me }: { me: Me }) {
  const members = useMembers();

  return (
    <Screen
      title="People"
      back={{ to: "/", label: "Account" }}
      actions={<AddMemberDialog me={me} />}
    >
      <QueryContent
        query={members}
        skeleton={<MemberListSkeleton />}
        errorTitle="Couldn’t load people"
        isEmpty={(items) => items.length === 0}
        empty={
          <EmptyState
            icon={<UsersIcon />}
            title="Nobody yet"
            description="Add someone to let them sign in to your apps."
            action={<AddMemberDialog me={me} size="default" />}
          />
        }
      >
        {(items) => (
          <MemberList
            me={me}
            members={items}
            hasMore={members.hasNextPage}
            loadingMore={members.isFetchingNextPage}
            onLoadMore={members.fetchNextPage}
          />
        )}
      </QueryContent>
    </Screen>
  );
}

export function AdminPage() {
  const me = useMe();

  if (me.data === undefined || me.data.manages.length === 0) {
    return <Navigate to="/" replace />;
  }

  return <People me={me.data} />;
}
