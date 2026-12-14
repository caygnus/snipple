import type { LayoutLoad } from "./$types";
import { base } from "#lib/base.ts";
import { redirect } from "@sveltejs/kit";
import { syncSharing } from "#lib/analytics.ts";
import { loadRuntime } from "#lib/runtime.ts";

export const load: LayoutLoad = async ({ url }) => {
  const rt = await loadRuntime();
  const { data } = await rt.supabase.auth.getSession();
  if (!data.session)
    redirect(
      307,
      `${base}/sign-in?next=${encodeURIComponent(url.pathname + url.search)}`,
    );
  await syncSharing(rt);
  return { rt };
};
