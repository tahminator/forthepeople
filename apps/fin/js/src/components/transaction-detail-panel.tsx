import type { To } from "react-router";

import { PanelPage } from "@forthepeople/ui/components/page";
import { DetailListSkeleton } from "@forthepeople/ui/components/skeletons";
import { useDetailTitle } from "@forthepeople/ui/lib/hooks/use-detail-title";

import { TransactionDetailView } from "@/components/transaction-detail";
import { useTransaction } from "@/lib/queries/transactions";

interface TransactionDetailPanelProps {
  transactionId: string;
  backLabel: string;
  backTo: To;
}

export function TransactionDetailPanel({
  transactionId,
  backLabel,
  backTo,
}: TransactionDetailPanelProps) {
  const title = useDetailTitle("Transaction");
  const transaction = useTransaction(transactionId);

  return (
    <PanelPage
      title={title}
      backLabel={backLabel}
      backTo={backTo}
      query={transaction}
      skeleton={<DetailListSkeleton sections={[1, 7, 3]} />}
    >
      {(data) => <TransactionDetailView data={data} />}
    </PanelPage>
  );
}
