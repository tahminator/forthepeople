import { useMutation } from "@tanstack/react-query";

import { copyText } from "@/lib/api";

export function useCopyText() {
  return useMutation({ mutationFn: copyText });
}
