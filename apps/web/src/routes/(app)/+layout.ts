import type { LayoutLoad } from "./$types";
import { redirect } from "@sveltejs/kit";
import { loadRuntime } from "#lib/runtime.ts";

export const load: LayoutLoad = async ({ url }) => {
  const rt = await loadRuntime();
  const { data } = await rt.supabase.auth.getSession();
  if (!data.session)
    redirect(
      307,
      `/sign-in?next=${encodeURIComponent(url.pathname + url.search)}`,
    );
  return { rt };
};
