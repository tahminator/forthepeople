import { FileTextIcon, UserRoundIcon } from "lucide-react";

import { DeleteAccountCard } from "@/app/_components/delete-account/delete-account-card";
import { SettingsLinkRow } from "@/app/settings/_components/settings-link-row";
import { SignOutRow } from "@/app/settings/_components/sign-out-row";
import { DetailPanel } from "@/components/detail-panel";
import { ErrorState } from "@/components/error-state";
import { ListRow, ListRowLabel, ListSection } from "@/components/list-section";
import { DetailListSkeleton } from "@/components/skeletons";
import { Badge } from "@/components/ui/badge";
import { useMe } from "@/lib/queries/me";

function ProfileSection({
  name,
  email,
  isAdmin,
}: {
  name: string | null;
  email: string;
  isAdmin: boolean;
}) {
  return (
    <ListSection header="Signed in">
      <ListRow>
        <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-chart-4/15 text-chart-4">
          <UserRoundIcon className="size-5" aria-hidden="true" />
        </span>
        <ListRowLabel title={name ?? email} subtitle={name === null ? undefined : email} />
        {isAdmin ? <Badge variant="secondary">Admin</Badge> : null}
      </ListRow>
    </ListSection>
  );
}

function AccountContent() {
  const me = useMe();

  if (me.isPending) {
    return <DetailListSkeleton />;
  }

  if (me.isError) {
    return <ErrorState title="Couldn’t load your account" error={me.error} onRetry={me.refetch} />;
  }

  return (
    <>
      <ProfileSection name={me.data.name} email={me.data.email} isAdmin={me.data.isAdmin} />
      <ListSection>
        <SettingsLinkRow
          to="/terms"
          icon={<FileTextIcon />}
          iconClassName="bg-muted text-muted-foreground"
          title="Terms"
          subtitle="Terms you accepted"
        />
      </ListSection>
      <ListSection>
        <SignOutRow />
      </ListSection>
      <DeleteAccountCard />
    </>
  );
}

export function AccountPage() {
  return (
    <DetailPanel title="Account" backLabel="Settings" backTo="/settings">
      <AccountContent />
    </DetailPanel>
  );
}
