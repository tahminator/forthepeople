import { useQueryClient } from "@tanstack/react-query";
import type { QueryKey } from "@tanstack/react-query";

export interface OptimisticContext<Data> {
  previous: Data | undefined;
}

export function useOptimisticUpdate<Data>(queryKey: QueryKey) {
  const queryClient = useQueryClient();

  return {
    async apply(update: (data: Data) => Data): Promise<OptimisticContext<Data>> {
      await queryClient.cancelQueries({ queryKey });

      const previous = queryClient.getQueryData<Data>(queryKey);

      queryClient.setQueryData<Data>(queryKey, (current) =>
        current === undefined ? current : update(current),
      );

      return { previous };
    },
    rollback(context: OptimisticContext<Data> | undefined) {
      queryClient.setQueryData<Data>(queryKey, context?.previous);
    },
    settle() {
      return queryClient.invalidateQueries({ queryKey });
    },
  };
}
