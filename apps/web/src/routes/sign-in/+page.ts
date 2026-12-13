import type { PageLoad } from "./$types";
import { redirect } from "@sveltejs/kit";
import { loadRuntime } from "#lib/runtime.ts";
import { safeNext } from "#lib/safe-next.ts";

export const load: PageLoad = async ({ url }) => {
  const rt = await loadRuntime();
  const { data } = await rt.supabase.auth.getSession();
  if (data.session) redirect(307, safeNext(url.searchParams.get("next")));
  return { rt };
};
