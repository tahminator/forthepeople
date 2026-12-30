import { $api } from "@forthepeople/platform/lib/api/client";

import type { CarrierId } from "@/lib/package-carriers";

const freshFor = 5 * 60_000;

export function usePackageStatus(carrier: CarrierId, number: string) {
  return $api.useQuery(
    "get",
    "/api/packages/{carrier}/{number}",
    { params: { path: { carrier, number } } },
    { staleTime: freshFor, retry: false },
  );
}
