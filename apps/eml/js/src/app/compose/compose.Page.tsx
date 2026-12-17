import { useRef } from "react";
import { Outlet } from "react-router";

import { ComposeSheetContext } from "@/lib/compose-sheet";

export function ComposePage() {
  const sheetRef = useRef<HTMLElement>(null);

  return (
    <ComposeSheetContext value={sheetRef}>
      <div
        aria-hidden="true"
        className="fixed inset-0 z-40 animate-in bg-black/35 duration-300 fade-in"
      />
      <section
        ref={sheetRef}
        aria-label="Compose"
        data-scroll-lock=""
        className="fixed inset-x-0 top-[calc(env(safe-area-inset-top)+0.75rem)] bottom-0 z-40 mx-auto w-full max-w-2xl animate-in overflow-y-auto overscroll-contain rounded-t-[26px] bg-background shadow-[0_-8px_40px_rgba(0,0,0,0.25)] duration-350 ease-[cubic-bezier(0.2,0.9,0.25,1)] slide-in-from-bottom motion-reduce:animate-none dark:ring-[0.5px] dark:ring-white/10"
      >
        <Outlet />
      </section>
    </ComposeSheetContext>
  );
}
