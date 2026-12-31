import { DownloadIcon } from "lucide-react";

import { Button } from "@forthepeople/ui/components/ui/button";

import { desktopDownloadUrl } from "@/lib/desktop-download";
import { useDesktopDownload } from "@/lib/queries/desktop-download";

export function WebSignIn() {
  const system = useDesktopDownload();

  return (
    <div className="flex flex-col gap-2">
      <Button size="lg" asChild>
        <a href="/auth/google/login">Sign in with Google</a>
      </Button>
      {system === null ? null : (
        <Button variant="ghost" size="lg" asChild>
          <a href={desktopDownloadUrl} target="_blank" rel="noopener noreferrer">
            <DownloadIcon />
            Get spot for {system}
          </a>
        </Button>
      )}
    </div>
  );
}
