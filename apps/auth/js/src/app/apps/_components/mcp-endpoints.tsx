import { CheckIcon, CopyIcon } from "lucide-react";

import { ListRow, ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { useCopy } from "@forthepeople/ui/lib/hooks/use-copy";

import type { AppAccess } from "@/lib/types/api";

function EndpointRow({ app }: { app: AppAccess }) {
  const endpoint = `${app.url}/mcp`;
  const clipboard = useCopy(endpoint, "Couldn’t copy. Select the URL instead.");

  return (
    <ListRow>
      <img
        src={`${app.url}/logo.svg`}
        alt=""
        width={32}
        height={32}
        className="size-8 shrink-0 rounded-[22%] bg-muted"
      />
      <ListRowLabel title={app.app} subtitle={<code className="select-all">{endpoint}</code>} />
      <Button
        size="icon-sm"
        variant="ghost"
        aria-label={`Copy the ${app.app} MCP server URL`}
        onClick={() => {
          void clipboard.copy();
        }}
      >
        {clipboard.copied ? <CheckIcon /> : <CopyIcon />}
      </Button>
    </ListRow>
  );
}

export function McpEndpoints({ apps }: { apps: AppAccess[] }) {
  if (apps.length === 0) {
    return null;
  }

  return (
    <ListSection
      header="MCP servers"
      footer={
        <>
          In Claude, add a custom connector with one of these URLs. In Claude Code, run{" "}
          <code className="[overflow-wrap:anywhere]">claude mcp add --transport http</code> with the
          app’s name and URL. You approve each one here.
        </>
      }
    >
      {apps.map((app) => (
        <EndpointRow key={app.app} app={app} />
      ))}
    </ListSection>
  );
}
