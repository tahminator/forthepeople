import {
  BoldIcon,
  ItalicIcon,
  LinkIcon,
  ListIcon,
  ListOrderedIcon,
  PenLineIcon,
} from "lucide-react";
import type { ReactNode } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Input } from "@forthepeople/ui/components/ui/input";
import { Popover, PopoverAnchor, PopoverContent } from "@forthepeople/ui/components/ui/popover";
import { useKeyboardInset } from "@forthepeople/ui/lib/hooks/use-keyboard-inset";

import type { EditorCommand, useEditorCommands } from "@/lib/hooks/use-editor-commands";

interface ToolButtonProps {
  label: string;
  onPress: () => void;
  children: ReactNode;
}

function ToolButton({ label, onPress, children }: ToolButtonProps) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon-lg"
      aria-label={label}
      className="text-foreground"
      onMouseDown={(event) => {
        event.preventDefault();
      }}
      onClick={onPress}
    >
      {children}
    </Button>
  );
}

const commands: Record<EditorCommand, { label: string; icon: ReactNode }> = {
  bold: { label: "Bold", icon: <BoldIcon /> },
  italic: { label: "Italic", icon: <ItalicIcon /> },
  insertUnorderedList: { label: "Bulleted list", icon: <ListIcon /> },
  insertOrderedList: { label: "Numbered list", icon: <ListOrderedIcon /> },
};

function CommandButton({
  command,
  onRun,
}: {
  command: EditorCommand;
  onRun: (command: EditorCommand) => void;
}) {
  return (
    <ToolButton
      label={commands[command].label}
      onPress={() => {
        onRun(command);
      }}
    >
      {commands[command].icon}
    </ToolButton>
  );
}

export function EditorToolbar({
  tools,
  onInsertSignature,
}: {
  tools: ReturnType<typeof useEditorCommands>;
  onInsertSignature?: (() => void) | undefined;
}) {
  const inset = useKeyboardInset();

  return (
    <div
      className="fixed inset-x-0 z-30 flex justify-center px-4 pb-[calc(env(safe-area-inset-bottom)+0.75rem)]"
      style={{ bottom: inset }}
    >
      <Popover open={tools.link.open} onOpenChange={tools.setLinkOpen}>
        <PopoverAnchor asChild>
          <div
            role="toolbar"
            aria-label="Formatting"
            className="flex items-center rounded-full glass px-1"
          >
            <CommandButton command="bold" onRun={tools.run} />
            <CommandButton command="italic" onRun={tools.run} />
            <ToolButton
              label="Link"
              onPress={() => {
                tools.setLinkOpen(true);
              }}
            >
              <LinkIcon />
            </ToolButton>
            <CommandButton command="insertUnorderedList" onRun={tools.run} />
            <CommandButton command="insertOrderedList" onRun={tools.run} />
            {onInsertSignature === undefined ? null : (
              <ToolButton label="Insert signature" onPress={onInsertSignature}>
                <PenLineIcon />
              </ToolButton>
            )}
          </div>
        </PopoverAnchor>
        <PopoverContent side="top" align="center" className="w-72">
          <form
            className="flex gap-2"
            onSubmit={(event) => {
              event.preventDefault();
              tools.applyLink();
            }}
          >
            <Input
              type="url"
              inputMode="url"
              aria-label="Link address"
              placeholder="example.com"
              autoCapitalize="none"
              value={tools.link.url}
              onChange={(event) => {
                tools.setLinkUrl(event.target.value);
              }}
            />
            <Button type="submit" disabled={tools.link.url.trim().length === 0}>
              Add
            </Button>
          </form>
        </PopoverContent>
      </Popover>
    </div>
  );
}
