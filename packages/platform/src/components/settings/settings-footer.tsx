import { Link } from "react-router";

import { useVersion } from "@forthepeople/platform/lib/queries/version";

export function SettingsFooter() {
  const version = useVersion().data?.version;

  return (
    <div className="flex flex-col items-center px-1 text-center type-footnote text-muted-foreground">
      <Link
        to="/settings/terms"
        className="inline-flex min-h-11 items-center rounded-full px-3 font-medium text-primary outline-none focus-visible:ring-4 focus-visible:ring-ring/35 active:opacity-70"
      >
        Terms you accepted
      </Link>
      {version === undefined || version === null ? null : <p>{version}</p>}
    </div>
  );
}
