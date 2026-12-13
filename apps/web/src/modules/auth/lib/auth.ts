import { base } from "#lib/base.ts";
import type { Runtime } from "#lib/runtime.ts";
import { safeNext } from "#lib/safe-next.ts";

export const callbackUrl = (origin: string, next: string): string =>
  `${origin}${base}/auth/callback?next=${encodeURIComponent(safeNext(next))}`;

export const signInWithGoogle = async (
  rt: Runtime,
  next: string,
): Promise<void> => {
  const { error } = await rt.supabase.auth.signInWithOAuth({
    provider: "google",
    options: { redirectTo: callbackUrl(location.origin, next) },
  });
  if (error) throw error;
};

export const sendMagicLink = async (
  rt: Runtime,
  email: string,
  next: string,
): Promise<void> => {
  const { error } = await rt.supabase.auth.signInWithOtp({
    email,
    options: { emailRedirectTo: callbackUrl(location.origin, next) },
  });
  if (error) throw error;
};

export const callbackError = (
  params: Pick<URLSearchParams, "get">,
  exchangeError?: { message: string },
): string | null => {
  const description = params.get("error_description");
  if (description)
    return `Sign-in didn't work: ${description.replace(/\.$/, "")}.`;
  if (!exchangeError) return null;
  return /code verifier/i.test(exchangeError.message)
    ? "Open the link in the same browser you asked for it in."
    : "That sign-in link has expired or was already used. Ask for a new one.";
};
