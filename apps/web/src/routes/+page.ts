import type { PageLoad } from "./$types";
import { loadRuntime } from "#lib/runtime.ts";
import { rootView } from "#modules/landing/lib/landing.ts";

export const load: PageLoad = async () => {
  const rt = await loadRuntime();
  const { data } = await rt.supabase.auth.getSession();
  return { rt, view: rootView(data.session) };
};
