import { createClient, type SupabaseClient } from "@supabase/supabase-js";

import {
  connectServer,
  ensureServer,
  getServer,
  normalizeServerUrl,
  type ServerSettings,
} from "./server";

export class AuthError extends Error {
  constructor(public code: "cancelled" | "failed") {
    super(code);
    this.name = "AuthError";
  }
}

const slot = (key: string) => `local:${key}` as const;

export const storageAdapter = {
  getItem: async (key: string): Promise<string | null> =>
    storage.getItem<string>(slot(key)),
  setItem: async (key: string, value: string): Promise<void> =>
    storage.setItem(slot(key), value),
  removeItem: async (key: string): Promise<void> =>
    storage.removeItem(slot(key)),
};

const clients = new Map<string, SupabaseClient>();

const clientFor = ({ baseUrl, config }: ServerSettings): SupabaseClient => {
  const key = `${baseUrl}|${config.supabase_url}|${config.supabase_anon_key}`;
  let client = clients.get(key);
  if (!client) {
    client = createClient(config.supabase_url, config.supabase_anon_key, {
      auth: {
        flowType: "pkce",
        storage: storageAdapter,
        persistSession: true,
        autoRefreshToken: true,
        detectSessionInUrl: false,
      },
    });
    clients.set(key, client);
  }
  return client;
};

export const signInWithGoogle = async (): Promise<void> => {
  const auth = clientFor(await ensureServer()).auth;
  const { data, error } = await auth.signInWithOAuth({
    provider: "google",
    options: {
      redirectTo: browser.identity.getRedirectURL(),
      skipBrowserRedirect: true,
      queryParams: { prompt: "select_account" },
    },
  });
  if (error) throw new AuthError("failed");

  let redirected: string | undefined;
  try {
    redirected = await browser.identity.launchWebAuthFlow({
      url: data.url,
      interactive: true,
    });
  } catch {
    throw new AuthError("cancelled");
  }
  if (!redirected) throw new AuthError("cancelled");

  const params = new URL(redirected).searchParams;
  if (params.has("error")) throw new AuthError("cancelled");
  const code = params.get("code");
  if (!code) throw new AuthError("failed");
  const exchanged = await auth.exchangeCodeForSession(code);
  if (exchanged.error) throw new AuthError("failed");
};

export const getAccessToken = async (): Promise<string | null> => {
  const server = await getServer();
  if (!server) return null;
  const { data } = await clientFor(server).auth.getSession();
  return data.session?.access_token ?? null;
};

export const signOut = async (): Promise<void> => {
  const server = await getServer();
  if (!server) return;
  await clientFor(server).auth.signOut({ scope: "local" });
};

export const switchServer = async (input: string): Promise<ServerSettings> => {
  const next = normalizeServerUrl(input);
  const prev = await getServer();
  if (prev && prev.baseUrl !== next) await signOut();
  return connectServer(next);
};
