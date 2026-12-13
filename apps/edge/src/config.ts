import process from "node:process";

const env = (name: string, fallback = ""): string => {
  const value = process.env[name]?.trim();
  if (value === undefined || value === "") return fallback;
  return value;
};

export const apiUrl = env("PUBLIC_API_URL", "http://localhost:8080");
export const supabaseUrl = env(
  "SNIPPLE_SUPABASE_URL",
  "http://localhost:54321",
);
export const posthogHost = env(
  "SNIPPLE_POSTHOG_HOST",
  "https://eu.i.posthog.com",
);
export const androidPackage = env(
  "SNIPPLE_ANDROID_PACKAGE_NAME",
  "com.caygnus.snipple",
);
export const androidCert = env("SNIPPLE_ANDROID_CERT_SHA256");
export const webEnv = { ...process.env, PUBLIC_API_URL: apiUrl };
