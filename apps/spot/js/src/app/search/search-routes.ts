import type { RouteObject } from "react-router";

import { ResultsPage } from "@/app/search/results.Page";
import { SearchPage } from "@/app/search/search.Page";

export const searchRoutes: RouteObject[] = [
  { path: "/search", Component: SearchPage },
  { path: "/search/:kind", Component: ResultsPage },
];
