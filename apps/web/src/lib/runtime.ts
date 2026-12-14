import { error } from "@sveltejs/kit";
import { createApiClient, type components } from "@snipple/api-client";
import { createClient, type SupabaseClient } from "@supabase/supabase-js";
import { errorMessage, unwrap } from "./api-error";
import { initAnalytics } from "./analytics";

export type ServerConfig = components["schemas"]["ServerConfig"];
export type ApiClient = ReturnType<typeof createApiClient>;
export interface Runtime {
  serverUrl: string;
  config: ServerConfig;
  api: ApiClient;
  supabase: SupabaseClient;
}

let memo: Promise<Runtime> | undefined;

const build = async (): Promise<Runtime> => {
  const serverUrl = import.meta.env.PUBLIC_API_URL ?? location.origin;
  const config = await unwrap(
    createApiClient(serverUrl, async () => {
      await Promise.resolve();
      return null;
    }).GET("/v1/config"),
  );
  const supabase = createClient(config.supabase_url, config.supabase_anon_key, {
    auth: {
      flowType: "pkce",
      persistSession: true,
      autoRefreshToken: true,
      detectSessionInUrl: false,
    },
  });
  initAnalytics(config, !!(await supabase.auth.getSession()).data.session);
  const api = createApiClient(
    serverUrl,
    async () =>
      (await supabase.auth.getSession()).data.session?.access_token ?? null,
  );
  return { serverUrl, config, api, supabase };
};

export const getRuntime = async (): Promise<Runtime> => {
  memo ??= build().catch((error_: unknown) => {
    memo = undefined;
    throw error_;
  });
  return memo;
};

export const loadRuntime = async (): Promise<Runtime> => {
  try {
    return await getRuntime();
  } catch (error_) {
    error(503, errorMessage(error_));
  }
};

export const resetRuntime = (): void => {
  memo = undefined;
};
