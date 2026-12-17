import { DeleteAccountDialog } from "@forthepeople/platform/components/account/delete-account-dialog";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@forthepeople/ui/components/ui/card";

export function DeleteAccountCard() {
  const { name } = useAppConfig();

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-destructive">Delete account</CardTitle>
        <CardDescription>
          Permanently erase your {name} account and everything in it. Nothing is kept.
        </CardDescription>
      </CardHeader>
      <CardContent>
        <DeleteAccountDialog />
      </CardContent>
    </Card>
  );
}
