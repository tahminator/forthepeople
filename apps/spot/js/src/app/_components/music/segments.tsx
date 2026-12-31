import { cn } from "@forthepeople/ui/lib/utils";

interface SegmentsProps<Value extends string> {
  label: string;
  options: readonly { value: Value; label: string }[];
  value: Value;
  onChange: (value: Value) => void;
}

export function Segments<Value extends string>({
  label,
  options,
  value,
  onChange,
}: SegmentsProps<Value>) {
  return (
    <fieldset className="flex rounded-full bg-fill/60 p-0.5">
      <legend className="sr-only">{label}</legend>
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          aria-pressed={option.value === value}
          className={cn(
            "min-h-9 flex-1 rounded-full px-2 type-subheadline outline-none focus-visible:ring-4 focus-visible:ring-ring/35",
            option.value === value
              ? "bg-card font-semibold shadow-[0_2px_8px_rgba(0,0,0,0.12)]"
              : "text-muted-foreground",
          )}
          onClick={() => {
            onChange(option.value);
          }}
        >
          {option.label}
        </button>
      ))}
    </fieldset>
  );
}
