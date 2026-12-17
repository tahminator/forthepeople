import { DeleteAccountDialog } from "@forthepeople/platform/components/account/delete-account-dialog";
import { GateLayout } from "@forthepeople/platform/components/gate-layout";
import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { useAcceptTerms } from "@forthepeople/platform/lib/queries/me";
import { FormError } from "@forthepeople/ui/components/form-error";
import { Button } from "@forthepeople/ui/components/ui/button";
import { Card, CardContent } from "@forthepeople/ui/components/ui/card";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";

export function TermsAcceptance() {
  const { name, terms } = useAppConfig();
  const accept = useAcceptTerms();

  return (
    <GateLayout title="Terms" intro={`Read and accept these terms to use ${name}.`}>
      <Card>
        <CardContent>{terms}</CardContent>
      </Card>
      {accept.isError ? <FormError title="Couldn’t save your answer" error={accept.error} /> : null}
      <Button
        disabled={accept.isPending}
        onClick={() => {
          accept.mutate({});
        }}
      >
        {accept.isPending ? <Spinner /> : null}I agree
      </Button>
      <p className="px-1 text-center type-footnote text-muted-foreground">
        Don’t agree? You can delete your account and everything in it instead.
      </p>
      <DeleteAccountDialog subtle />
    </GateLayout>
  );
}
