import { useLocation, useNavigate } from "react-router";
import { z } from "zod";

const rootState = z.object({ root: z.literal(true) });

export function useCloseComposer(): () => void {
  const navigate = useNavigate();
  const location = useLocation();
  const atRoot = location.key === "default" || rootState.safeParse(location.state).success;

  return () => {
    if (atRoot) {
      void navigate("/", { replace: true });
    } else {
      void navigate(-1);
    }
  };
}
