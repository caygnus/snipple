import { goto } from "$app/navigation";
import { base } from "#lib/base.ts";
import { MutationCache, QueryCache, QueryClient } from "@tanstack/svelte-query";
import { ApiError } from "./api-error";

// sign-out.ts imports queryClient, so it loads on demand.
const signInAgain = async (): Promise<void> => {
  try {
    const { signOut } = await import("./sign-out.ts");
    await signOut();
  } finally {
    await goto(
      `${base}/sign-in?next=${encodeURIComponent(location.pathname + location.search)}`,
    );
  }
};

const on401 = (e: Error): void => {
  if (e instanceof ApiError && e.status === 401)
    signInAgain().catch(() => null);
};

export const queryClient = new QueryClient({
  queryCache: new QueryCache({ onError: on401 }),
  mutationCache: new MutationCache({ onError: on401 }),
  defaultOptions: { queries: { retry: 1, staleTime: 30_000 } },
});
