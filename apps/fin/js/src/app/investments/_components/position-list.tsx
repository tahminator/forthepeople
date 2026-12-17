import { ListLinkRow, ListSection } from "@forthepeople/ui/components/list-section";
import { cn } from "@forthepeople/ui/lib/utils";

import { holdingLink } from "@/app/investments/_components/investments-search";
import { toneClasses } from "@/components/change-label";
import { changeTone, formatMoney, formatPercent, formatShares } from "@/lib/format";
import type { PortfolioRange, PositionPerformance } from "@/lib/types/api";

function isCash(position: PositionPerformance): boolean {
  return position.securityType === "cash";
}

function positionTitle(position: PositionPerformance): string {
  return isCash(position) ? "Cash" : (position.ticker ?? position.name ?? "Unknown security");
}

function positionSubtitle(position: PositionPerformance): string {
  if (isCash(position)) {
    return "Uninvested cash";
  }

  return position.ticker === null || position.name === null
    ? formatShares(position.quantity)
    : `${position.name} · ${formatShares(position.quantity)}`;
}

function positionChangeLabel(position: PositionPerformance, currency: string): string {
  if (position.marketPriceChange !== null) {
    return position.marketPriceChangePercent === null
      ? formatMoney(position.marketPriceChange, currency)
      : formatPercent(position.marketPriceChangePercent);
  }

  return position.changePercent === null
    ? formatMoney(position.change, currency)
    : formatPercent(position.changePercent);
}

function TickerBadge({ position }: { position: PositionPerformance }) {
  const label = isCash(position) ? "$" : (position.ticker ?? position.name ?? "?").slice(0, 4);

  return (
    <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-fill type-caption2 font-bold">
      {label}
    </span>
  );
}

interface PositionListProps {
  positions: PositionPerformance[];
  currency: string;
  range: PortfolioRange;
  accountId?: string;
}

export function PositionList({ positions, currency, range, accountId }: PositionListProps) {
  if (positions.length === 0) {
    return null;
  }

  return (
    <ListSection
      header="Holdings"
      footer="When market data is available, the percentage is the security's price change, independent of shares owned. Dollar change reflects your position."
    >
      {positions.map((position) => (
        <ListLinkRow
          key={position.securityId}
          to={holdingLink(range, position.securityId, accountId)}
          state={{ title: positionTitle(position) }}
          preventScrollReset
          leading={<TickerBadge position={position} />}
          title={positionTitle(position)}
          subtitle={positionSubtitle(position)}
          trailing={
            <div className="shrink-0 text-right">
              <p className="type-body tabular-nums">{formatMoney(position.value, currency)}</p>
              <p
                className={cn(
                  "type-subheadline tabular-nums",
                  toneClasses[changeTone(position.marketPriceChange ?? position.change)],
                )}
              >
                {positionChangeLabel(position, currency)}
              </p>
            </div>
          }
        />
      ))}
    </ListSection>
  );
}
