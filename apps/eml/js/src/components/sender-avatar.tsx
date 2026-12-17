import { cn } from "@forthepeople/ui/lib/utils";

import { useSenderLogoStatus } from "@/lib/hooks/use-sender-logo";
import {
  recordSenderLogoLoad,
  recordSenderLogoMissing,
  senderColorClass,
  senderDomain,
  senderInitials,
  senderLogoUrl,
} from "@/lib/sender-logos";
import type { Address } from "@/lib/types/api";

interface SenderAvatarProps {
  address: Address | undefined;
  badgeClassName?: string | undefined;
  className?: string;
}

export function SenderAvatar({ address, badgeClassName, className }: SenderAvatarProps) {
  const domain = senderDomain(address);
  const status = useSenderLogoStatus(domain);

  return (
    <span aria-hidden="true" className={cn("relative flex size-10 shrink-0", className)}>
      <SenderFace address={address} domain={domain} status={status} />
      {badgeClassName === undefined ? null : (
        <span
          className={cn(
            "absolute -right-0.5 -bottom-0.5 size-3.5 rounded-full ring-2 ring-card",
            badgeClassName,
          )}
        />
      )}
    </span>
  );
}

interface SenderFaceProps {
  address: Address | undefined;
  domain: string;
  status: ReturnType<typeof useSenderLogoStatus>;
}

function SenderFace({ address, domain, status }: SenderFaceProps) {
  return (
    <span
      className={cn(
        "relative flex size-full items-center justify-center overflow-hidden rounded-full text-white select-none",
        senderColorClass(address),
      )}
    >
      <span className="type-subheadline font-semibold tracking-tight">
        {senderInitials(address)}
      </span>
      {status === "none" ? null : (
        <span
          className={cn(
            "absolute inset-0 flex items-center justify-center rounded-full bg-white ring-1 ring-black/5 transition-opacity duration-200 ring-inset",
            status === "unknown" ? "opacity-0" : "opacity-100",
          )}
        >
          <img
            src={senderLogoUrl(domain)}
            alt=""
            decoding="async"
            draggable={false}
            referrerPolicy="no-referrer"
            className={cn("object-contain", status === "icon" ? "size-6" : "size-full")}
            onLoad={(event) => {
              recordSenderLogoLoad(domain, event.currentTarget);
            }}
            onError={() => {
              recordSenderLogoMissing(domain);
            }}
          />
        </span>
      )}
    </span>
  );
}
