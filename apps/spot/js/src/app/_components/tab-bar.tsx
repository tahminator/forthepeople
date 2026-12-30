import { HouseIcon, LibraryIcon, SearchIcon } from "lucide-react";

import { TabBar as SharedTabBar } from "@forthepeople/ui/components/tab-bar";

const items = [
  { to: "/", label: "Home", icon: <HouseIcon className="size-6" /> },
  { to: "/search", label: "Search", icon: <SearchIcon className="size-6" />, shortcut: "/" },
  { to: "/library", label: "Library", icon: <LibraryIcon className="size-6" /> },
];

export function TabBar() {
  return <SharedTabBar label="Sections" items={items} />;
}
