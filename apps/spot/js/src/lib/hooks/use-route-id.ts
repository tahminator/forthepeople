import { useParams } from "react-router";

export function useRouteId(): string {
  return useParams()["id"] ?? "";
}
