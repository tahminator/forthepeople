import { ListLinkRow, ListRow, ListSection } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

import { marketPerformanceLink } from "@/app/investments/_components/investments-search";
import {
  formatMoney,
  formatPercent,
  formatShares,
  formatSignedMoney,
  isNegative,
} from "@/lib/format";
import type { PortfolioRange, PositionPerformance } from "@/lib/types/api";

function DetailRow({ label, value, tone }: { label: string; value: string; tone?: "up" | "down" }) {
  return (
    <ListRow className="justify-between">
      <span className="type-body text-muted-foreground">{label}</span>
      <span
        className={cn(
          "type-body tabular-nums",
          tone === "up" ? "text-success" : null,
          tone === "down" ? "text-destructive" : null,
        )}
      >
        {value}
      </span>
    </ListRow>
  );
}

export function PositionDetails({
  position,
  currency,
  range,
  accountId,
}: {
  position: PositionPerformance;
  currency: string;
  range: PortfolioRange;
  accountId?: string | undefined;
}) {
  return (
    <ListSection
      header="Position"
      footer={
        position.marketPriced
          ? "Prices from Alpaca; charts trail the market by about 15 minutes."
          : "No market data for this holding; values use your brokerage's latest price."
      }
    >
      <DetailRow label="Shares" value={formatShares(position.quantity)} />
      <DetailRow label="Price" value={formatMoney(position.price, currency)} />
      {position.marketPriceChange === null ? null : (
        <ListLinkRow
          to={marketPerformanceLink(range, position.securityId, accountId)}
          state={{ title: position.ticker ?? position.name ?? "Market performance" }}
          preventScrollReset
          title={<span className="text-muted-foreground">Market price change</span>}
          trailing={
            <span
              className={cn(
                "shrink-0 type-body tabular-nums",
                isNegative(position.marketPriceChange) ? "text-destructive" : "text-success",
              )}
            >
              {position.marketPriceChangePercent === null
                ? formatSignedMoney(position.marketPriceChange, currency)
                : `${formatSignedMoney(position.marketPriceChange, currency)} (${formatPercent(position.marketPriceChangePercent)})`}
            </span>
          }
          chevron
        />
      )}
      <DetailRow label="Market value" value={formatMoney(position.value, currency)} />
      {position.averageCost === null ? null : (
        <DetailRow label="Average cost" value={formatMoney(position.averageCost, currency)} />
      )}
      {position.totalReturn === null ? null : (
        <DetailRow
          label="Total return"
          value={
            position.totalReturnPercent === null
              ? formatSignedMoney(position.totalReturn, currency)
              : `${formatSignedMoney(position.totalReturn, currency)} (${formatPercent(position.totalReturnPercent)})`
          }
          tone={isNegative(position.totalReturn) ? "down" : "up"}
        />
      )}
    </ListSection>
  );
}
