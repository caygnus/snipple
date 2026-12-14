import type { PageLoad } from "./$types";
import { syncSharing } from "#lib/analytics.ts";
import { loadRuntime } from "#lib/runtime.ts";
import { rootView } from "#modules/landing/lib/landing.ts";

export const load: PageLoad = async () => {
  const rt = await loadRuntime();
  const { data } = await rt.supabase.auth.getSession();
  const view = rootView(data.session);
  if (view === "find") await syncSharing(rt);
  return { rt, view };
};
