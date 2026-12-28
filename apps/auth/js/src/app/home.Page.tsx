import { AccountView } from "@/app/_components/account-view";
import { Screen } from "@/components/screen";
import { useMe } from "@/lib/queries/me";

export function HomePage() {
  const me = useMe();

  return (
    <Screen title="Account">{me.data === undefined ? null : <AccountView me={me.data} />}</Screen>
  );
}
