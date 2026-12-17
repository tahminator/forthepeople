import { FileTextIcon } from "lucide-react";
import { useLocation, useNavigate } from "react-router";

import { ListRowLabel, ListSection } from "@forthepeople/ui/components/list-section";

import { folderIcons, inboxCount, ScopeRow } from "@/app/_components/inbox/switcher-sections";
import type { SectionProps } from "@/app/_components/inbox/switcher-sections";
import { draftsPath, folderLabel, threadFolders } from "@/lib/mail-folders";
import type { ThreadFolder } from "@/lib/types/api";

function FolderRow({ folder, scope, counts, onDone }: SectionProps & { folder: ThreadFolder }) {
  const location = useLocation();

  return (
    <ScopeRow
      selected={location.pathname === "/" && scope.folder === folder}
      onSelect={() => {
        scope.selectFolder(folder);
        onDone();
      }}
      leading={folderIcons[folder]}
      label={<ListRowLabel title={folderLabel(folder)} />}
      count={folder === "inbox" ? inboxCount(scope, counts) : undefined}
    />
  );
}

function DraftsRow({ scope, onDone }: SectionProps) {
  const location = useLocation();
  const navigate = useNavigate();

  return (
    <ScopeRow
      selected={location.pathname === "/drafts"}
      onSelect={() => {
        void navigate(draftsPath(scope.mailboxId));
        onDone();
      }}
      leading={<FileTextIcon />}
      label={<ListRowLabel title="Drafts" />}
      count={undefined}
    />
  );
}

export function FoldersSection(props: SectionProps) {
  const [inbox, starred, sent, ...rest] = threadFolders;

  return (
    <ListSection header="Folders">
      {[inbox, starred, sent].map((folder) =>
        folder === undefined ? null : <FolderRow key={folder} folder={folder} {...props} />,
      )}
      <DraftsRow {...props} />
      {rest.map((folder) => (
        <FolderRow key={folder} folder={folder} {...props} />
      ))}
    </ListSection>
  );
}
