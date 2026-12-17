import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { Input } from "@forthepeople/ui/components/ui/input";

import { greetingFooter, greetingPlaceholder } from "@/lib/greetings";
import { useMailboxGreeting } from "@/lib/hooks/use-greetings";

export function MailboxGreetingField({ mailboxId }: { mailboxId: string }) {
  const greeting = useMailboxGreeting(mailboxId);

  return (
    <ListSection header="Greeting" footer={greetingFooter}>
      <ListRow>
        <Input
          key={`${mailboxId}:${greeting}`}
          name="greeting"
          defaultValue={greeting}
          placeholder={greetingPlaceholder}
          aria-label="Greeting"
          autoComplete="off"
          enterKeyHint="done"
          className="h-auto rounded-none bg-transparent px-0 focus-visible:ring-0"
        />
      </ListRow>
    </ListSection>
  );
}
