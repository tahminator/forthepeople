import { cn } from "cn";
import { Slider as SliderPrimitive } from "radix-ui";
import * as React from "react";

interface SliderProps extends React.ComponentProps<typeof SliderPrimitive.Root> {
  thumbLabel: string;
  thumbValueText: string;
}

function Slider({ className, thumbLabel, thumbValueText, ...props }: SliderProps) {
  return (
    <SliderPrimitive.Root
      data-slot="slider"
      className={cn(
        "relative flex h-7 w-full touch-none items-center select-none data-disabled:opacity-40",
        className,
      )}
      {...props}
    >
      <SliderPrimitive.Track
        data-slot="slider-track"
        className="relative h-1 grow overflow-hidden rounded-full bg-fill"
      >
        <SliderPrimitive.Range data-slot="slider-range" className="absolute h-full bg-primary" />
      </SliderPrimitive.Track>
      <SliderPrimitive.Thumb
        data-slot="slider-thumb"
        aria-label={thumbLabel}
        aria-valuetext={thumbValueText}
        className="block size-[27px] rounded-full bg-white shadow-[0_3px_8px_rgba(0,0,0,0.15),0_3px_1px_rgba(0,0,0,0.06)] outline-none focus-visible:ring-4 focus-visible:ring-ring/35"
      />
    </SliderPrimitive.Root>
  );
}

export { Slider };
