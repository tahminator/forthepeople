import { PlusIcon } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";

import { ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { errorMessage } from "@forthepeople/ui/lib/errors";

import { useCreateTask } from "@/lib/queries/tasks";
import type { TaskList } from "@/lib/types/api";

export function AddTaskRow({ list }: { list: TaskList }) {
  const [title, setTitle] = useState("");
  const create = useCreateTask();

  const add = () => {
    const trimmed = title.trim();

    if (trimmed === "") {
      return;
    }

    setTitle("");
    create.mutate(
      {
        params: { path: { accountId: list.accountId, listId: list.id } },
        body: { title: trimmed },
      },
      {
        onError: (error) => {
          setTitle((current) => (current === "" ? trimmed : current));
          toast.error("Couldn’t add task", { description: errorMessage(error) });
        },
      },
    );
  };

  return (
    <ListSection>
      <ListRow className="gap-3">
        <PlusIcon aria-hidden="true" className="size-5.5 shrink-0 text-primary" />
        <form
          className="min-w-0 flex-1"
          onSubmit={(event) => {
            event.preventDefault();
            add();
          }}
        >
          <input
            aria-label={`Add a task to ${list.name}`}
            placeholder={`Add to ${list.name}`}
            value={title}
            maxLength={1024}
            enterKeyHint="done"
            onChange={(event) => {
              setTitle(event.target.value);
            }}
            className="w-full bg-transparent type-body outline-none placeholder:text-muted-foreground"
          />
        </form>
      </ListRow>
    </ListSection>
  );
}
