import { CheckIcon, CopyIcon } from "lucide-react";

import { useAppConfig } from "@forthepeople/platform/lib/app-config";
import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Button } from "@forthepeople/ui/components/ui/button";
import { useCopy } from "@forthepeople/ui/lib/hooks/use-copy";

export function McpEndpoint() {
  const { name } = useAppConfig();
  const endpoint = `${globalThis.location.origin}/mcp`;
  const clipboard = useCopy(endpoint, "Couldn’t copy. Select the URL instead.");

  return (
    <ListSection
      header="MCP server"
      footer={
        <>
          In Claude, add a custom connector with this URL. In Claude Code, run{" "}
          <code className="[overflow-wrap:anywhere]">
            claude mcp add --transport http {name} {endpoint}
          </code>
          .
        </>
      }
    >
      <ListRow>
        <code className="min-w-0 flex-1 truncate type-body select-all">{endpoint}</code>
        <Button
          size="icon-sm"
          variant="ghost"
          aria-label="Copy MCP server URL"
          onClick={() => {
            void clipboard.copy();
          }}
        >
          {clipboard.copied ? <CheckIcon /> : <CopyIcon />}
        </Button>
      </ListRow>
    </ListSection>
  );
}
