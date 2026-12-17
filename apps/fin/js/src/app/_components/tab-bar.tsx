import {
  ChartLineIcon,
  HouseIcon,
  LandmarkIcon,
  PiggyBankIcon,
  ReceiptTextIcon,
} from "lucide-react";
import { useMatch } from "react-router";

import { TabBar as SharedTabBar } from "@forthepeople/ui/components/tab-bar";

import { useNotifications } from "@/lib/queries/notifications";

export function TabBar() {
  const notifications = useNotifications();
  const items = notifications.data?.items ?? [];
  const reauthCount = items.filter((item) => item.reauth !== undefined).length;
  const budgetCount = items.filter((item) => item.budget !== undefined).length;

  const spendingDetail = useMatch("/spending/*") !== null;
  const subscriptionDetail = useMatch("/subscriptions/*") !== null;

  return (
    <SharedTabBar
      label="Primary"
      items={[
        {
          to: "/",
          label: "Home",
          icon: <HouseIcon className="size-6" />,
          active: spendingDetail || subscriptionDetail,
        },
        {
          to: "/transactions",
          label: "Transactions",
          icon: <ReceiptTextIcon className="size-6" />,
          end: false,
        },
        {
          to: "/budgets",
          label: "Budgets",
          icon: <PiggyBankIcon className="size-6" />,
          badgeCount: budgetCount,
          end: false,
        },
        {
          to: "/investments",
          label: "Investments",
          icon: <ChartLineIcon className="size-6" />,
          end: false,
        },
        {
          to: "/connections",
          label: "Connections",
          icon: <LandmarkIcon className="size-6" />,
          badgeCount: reauthCount,
          end: false,
        },
      ]}
    />
  );
}
