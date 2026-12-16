export type TabBarMode = "shown" | "hidden";

export const TAB_BAR_MODE: TabBarMode = "hidden";

const clearance: Record<TabBarMode, string> = {
  shown: "pb-[calc(env(safe-area-inset-bottom)+6.5rem)]",
  hidden: "pb-[calc(env(safe-area-inset-bottom)+2rem)]",
};

export const TAB_BAR_CLEARANCE = clearance[TAB_BAR_MODE];
