import { ShellToolbar, ToolbarRefreshButton } from "@forthepeople/ui/components/shell-toolbar";

interface ToolbarProps {
  refreshing: boolean;
  onRefresh: () => void;
}

export function Toolbar({ refreshing, onRefresh }: ToolbarProps) {
  return (
    <ShellToolbar
      actions={
        <ToolbarRefreshButton
          desktopOnly
          label="Refresh all connections"
          refreshing={refreshing}
          onRefresh={onRefresh}
        />
      }
    />
  );
}
