import { QueryCache, QueryClient } from "@tanstack/svelte-query";

export const queryClient = new QueryClient({
  queryCache: new QueryCache(),
  defaultOptions: { queries: { retry: 1, staleTime: 30_000 } },
});
