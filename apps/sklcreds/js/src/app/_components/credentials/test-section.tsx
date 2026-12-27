import { PlayIcon } from "lucide-react";

import { FormError } from "@forthepeople/ui/components/form-error";
import { ListButtonRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Spinner } from "@forthepeople/ui/components/ui/spinner";

import { LoginJson } from "@/app/_components/credentials/login-json";
import { useTestCredentials } from "@/lib/queries/credentials";

export function TestSection() {
  const test = useTestCredentials();

  return (
    <>
      <ListSection header="Test" footer="Shows exactly what your AI assistant gets.">
        <ListButtonRow
          leading={
            <span className="flex size-7 items-center justify-center rounded-lg bg-primary text-primary-foreground">
              <PlayIcon className="size-4" />
            </span>
          }
          title="Test"
          disabled={test.isPending}
          trailing={test.isPending ? <Spinner /> : undefined}
          onClick={() => {
            test.mutate({});
          }}
        />
      </ListSection>
      {test.isError ? <FormError title="Couldn’t test your login" error={test.error} /> : null}
      {test.data === undefined ? null : <LoginJson login={test.data} />}
    </>
  );
}
