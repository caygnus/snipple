import { getRuntime } from "./runtime";
import { resetAnalytics } from "./analytics";
import { queryClient } from "./query-client";

export const signOut = async (): Promise<void> => {
  const rt = await getRuntime();
  await rt.supabase.auth.signOut({ scope: "local" });
  queryClient.clear();
  resetAnalytics();
};
