import { useId } from "react";

import { Button } from "@forthepeople/ui/components/ui/button";
import { Label } from "@forthepeople/ui/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@forthepeople/ui/components/ui/select";
import { Skeleton } from "@forthepeople/ui/components/ui/skeleton";

import type { DraftFields } from "@/app/compose/_hooks/draft-fields";
import { MailboxDot } from "@/components/mailbox-dot";
import { RecipientField } from "@/components/recipient-field";
import { useMailboxes } from "@/lib/queries/mailboxes";

interface ComposeFieldsProps {
  fields: DraftFields;
  seed: number;
  ccOpen: boolean;
  onToggleCc: () => void;
  onChange: (patch: Partial<DraftFields>) => void;
}

const rowClass =
  "relative flex min-h-12 items-center gap-3 px-4 py-2 not-first:before:absolute not-first:before:top-0 not-first:before:right-4 not-first:before:left-4 not-first:before:h-px not-first:before:bg-border";

const labelClass = "w-14 shrink-0 type-subheadline font-normal text-muted-foreground";

function FromField({
  mailboxId,
  seed,
  onChange,
}: {
  mailboxId: string;
  seed: number;
  onChange: (mailboxId: string) => void;
}) {
  const id = useId();
  const mailboxes = useMailboxes();

  if (mailboxes.isPending) {
    return (
      <div className={rowClass}>
        <span className={labelClass}>From</span>
        <Skeleton className="h-5 w-44" />
      </div>
    );
  }

  return (
    <div className={rowClass}>
      <Label htmlFor={id} className={labelClass}>
        From
      </Label>
      <Select
        key={`${seed}-${mailboxId}`}
        name="from"
        defaultValue={mailboxId}
        onValueChange={onChange}
      >
        <SelectTrigger
          id={id}
          className="h-8 flex-1 rounded-none bg-transparent px-0 focus-visible:ring-0"
        >
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {(mailboxes.data?.items ?? []).map((mailbox) => (
            <SelectItem key={mailbox.id} value={mailbox.id}>
              <MailboxDot color={mailbox.color} />
              {mailbox.email}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}

export function ComposeFields({ fields, seed, ccOpen, onToggleCc, onChange }: ComposeFieldsProps) {
  const subjectId = useId();

  return (
    <div className="overflow-hidden rounded-[26px] bg-card">
      <FromField
        mailboxId={fields.mailboxId}
        seed={seed}
        onChange={(mailboxId) => {
          onChange({ mailboxId });
        }}
      />
      <RecipientField
        label="To"
        recipients={fields.to}
        onChange={(to) => {
          onChange({ to });
        }}
        action={
          ccOpen ? null : (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="h-7 rounded-full px-2.5 text-primary"
              onClick={onToggleCc}
            >
              Cc/Bcc
            </Button>
          )
        }
      />
      {ccOpen ? (
        <>
          <RecipientField
            label="Cc"
            recipients={fields.cc}
            onChange={(cc) => {
              onChange({ cc });
            }}
          />
          <RecipientField
            label="Bcc"
            recipients={fields.bcc}
            onChange={(bcc) => {
              onChange({ bcc });
            }}
          />
        </>
      ) : null}
      <div className={rowClass}>
        <Label htmlFor={subjectId} className={labelClass}>
          Subject
        </Label>
        <input
          id={subjectId}
          type="text"
          value={fields.subject}
          placeholder="Subject"
          autoCapitalize="sentences"
          className="h-8 min-w-0 flex-1 bg-transparent type-body outline-none placeholder:text-label-tertiary"
          onChange={(event) => {
            onChange({ subject: event.target.value });
          }}
        />
      </div>
    </div>
  );
}
