import { SelectField } from "@forthepeople/ui/components/select-field";
import { TextField } from "@forthepeople/ui/components/text-field";
import { SelectItem } from "@forthepeople/ui/components/ui/select";
import { formText } from "@forthepeople/ui/lib/form-data";

import type { ServerSettings } from "@/lib/types/api";

interface ServerFieldsProps {
  name: "imap" | "smtp";
  label: string;
  defaults: ServerSettings;
}

export function ServerFields({ name, label, defaults }: ServerFieldsProps) {
  return (
    <fieldset className="flex flex-col gap-4">
      <legend className="mb-3 type-headline">{label}</legend>
      <TextField
        label="Host"
        name={`${name}Host`}
        defaultValue={defaults.host}
        required
        autoCapitalize="none"
        autoComplete="off"
        spellCheck={false}
      />
      <div className="grid grid-cols-2 gap-3">
        <TextField
          label="Port"
          name={`${name}Port`}
          type="number"
          inputMode="numeric"
          min={1}
          max={65_535}
          defaultValue={defaults.port}
          required
        />
        <SelectField label="Security" name={`${name}Security`} defaultValue={defaults.security}>
          <SelectItem value="tls">SSL/TLS</SelectItem>
          <SelectItem value="starttls">STARTTLS</SelectItem>
        </SelectField>
      </div>
    </fieldset>
  );
}

export function readServerFields(form: FormData, name: "imap" | "smtp"): ServerSettings {
  return {
    host: formText(form, `${name}Host`),
    port: Number(formText(form, `${name}Port`)),
    security: formText(form, `${name}Security`) === "starttls" ? "starttls" : "tls",
  };
}
