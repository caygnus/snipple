import type { Runtime } from "#lib/runtime.ts";

export interface AuthorizationDetails {
  client?: { name?: string; uri?: string; logo_uri?: string };
  redirect_uri?: string;
  scope?: string;
  user?: { email?: string };
  redirect_url?: string;
}

export interface ConsentView {
  clientName: string;
  redirectHost: string;
  scopes: string[];
  alreadyApproved?: string;
}

const SCOPE_LABELS: Record<string, string> = {
  openid: "Confirm it's you",
  email: "See your email address",
  profile: "See your name and picture",
};

const filled = (s: string | null | undefined): string | undefined => {
  const t = s?.trim();
  if (!t) return undefined;
  return t;
};

export const authorizationId = (
  params: Pick<URLSearchParams, "get">,
): string | null => filled(params.get("authorization_id")) ?? null;

export const scopeLabels = (scope: string): string[] =>
  scope
    .split(/\s+/)
    .filter(Boolean)
    .map((s) => SCOPE_LABELS[s] ?? s);

export const consentView = (d: AuthorizationDetails): ConsentView => {
  const uri = d.redirect_uri ?? "";
  return {
    clientName: filled(d.client?.name) ?? "An unnamed app",
    redirectHost: filled(URL.parse(uri)?.host) ?? uri,
    scopes: scopeLabels(d.scope ?? ""),
    alreadyApproved: d.redirect_url,
  };
};

export const safeRedirect = (url: string): string => {
  if (/^(?:javascript|data|vbscript):/i.test(URL.parse(url)?.protocol ?? ""))
    throw new Error("unsafe redirect");
  return url;
};

export const getDetails = async (
  rt: Runtime,
  id: string,
): Promise<AuthorizationDetails> => {
  const { data, error } =
    await rt.supabase.auth.oauth.getAuthorizationDetails(id);
  if (error) throw error;
  return data;
};

export const decide = async (
  rt: Runtime,
  id: string,
  approve: boolean,
): Promise<string> => {
  const oauth = rt.supabase.auth.oauth;
  const options = { skipBrowserRedirect: true };
  const { data, error } = approve
    ? await oauth.approveAuthorization(id, options)
    : await oauth.denyAuthorization(id, options);
  if (error) throw error;
  return safeRedirect(data.redirect_url);
};
