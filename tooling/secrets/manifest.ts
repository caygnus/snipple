export type Env = "dev" | "staging" | "prod";

export const ENVS: Env[] = ["dev", "staging", "prod"];
export const PLACEHOLDER = "__FILL_ME__";

export interface Key {
  name: string;
  folder: string;
  envs: Env[];
  optional: boolean;
  manual: boolean;
}

interface Options {
  envs?: Env[];
  optional?: true;
  manual?: true;
}

const group = (folder: string, names: string[], options: Options = {}): Key[] =>
  names.map((name) => ({
    name,
    folder,
    envs: options.envs ?? ENVS,
    optional: Boolean(options.optional ?? options.manual),
    manual: Boolean(options.manual),
  }));

const LIVE: Env[] = ["staging", "prod"];
const PROD: Env[] = ["prod"];
const DEV: Env[] = ["dev"];

export const DEPLOY_FOLDERS = [
  "supabase",
  "ai",
  "billing",
  "telegram",
  "mail",
  "push",
  "analytics",
  "youtube",
  "app",
  "deploy",
];

export const KEYS: Key[] = [
  ...group("supabase", [
    "SNIPPLE_DATABASE_URL",
    "SNIPPLE_MIGRATE_DATABASE_URL",
    "SNIPPLE_APP_RW_PASSWORD",
    "SNIPPLE_SUPABASE_URL",
    "SNIPPLE_SUPABASE_ANON_KEY",
    "SNIPPLE_SUPABASE_SECRET_KEY",
  ]),
  ...group("ai", ["SNIPPLE_AI_GATEWAY_API_KEY"]),
  ...group(
    "billing",
    [
      "SNIPPLE_DODO_PAYMENTS_API_KEY",
      "SNIPPLE_DODO_PAYMENTS_WEBHOOK_KEY",
      "SNIPPLE_DODO_PRODUCT_ID",
    ],
    { optional: true },
  ),
  ...group("billing", ["SNIPPLE_DODO_PAYMENTS_ENVIRONMENT"], { manual: true }),
  ...group(
    "telegram",
    ["SNIPPLE_TELEGRAM_BOT_TOKEN", "SNIPPLE_TELEGRAM_BOT_USERNAME"],
    { optional: true },
  ),
  ...group("telegram", ["SNIPPLE_OPERATOR_TELEGRAM_CHAT_ID"], { manual: true }),
  ...group(
    "mail",
    ["SNIPPLE_RESEND_API_KEY", "SNIPPLE_WAITLIST_IOS_SEGMENT_ID"],
    { optional: true },
  ),
  ...group(
    "push",
    ["SNIPPLE_FIREBASE_PROJECT_ID", "SNIPPLE_FIREBASE_SERVICE_ACCOUNT_JSON"],
    { optional: true },
  ),
  ...group(
    "analytics",
    ["SNIPPLE_POSTHOG_KEY", "SNIPPLE_POSTHOG_PERSONAL_API_KEY"],
    { optional: true },
  ),
  ...group("youtube", ["SNIPPLE_YOUTUBE_API_KEY"], { optional: true }),
  ...group("app", ["SNIPPLE_PUBLIC_URL", "SNIPPLE_ADMIN_PASSWORD"]),
  ...group("app", ["SNIPPLE_WEB_APP_URL"], { manual: true }),
  ...group("app", ["SNIPPLE_ANDROID_CERT_SHA256"], {
    manual: true,
    envs: PROD,
  }),
  ...group(
    "deploy",
    ["KAMAL_REGISTRY_PASSWORD", "DEPLOY_HOST", "DEPLOY_USER", "SITE_DOMAIN"],
    { envs: LIVE },
  ),
  ...group("deploy", ["DEPLOY_SSH_PRIVATE_KEY"], {
    envs: LIVE,
    optional: true,
  }),
  ...group("web", ["API_ORIGIN", "SUPABASE_URL"]),
  ...group(
    "web",
    ["WEB_HOST", "CLOUDFLARE_API_TOKEN", "CLOUDFLARE_ACCOUNT_ID"],
    {
      envs: LIVE,
    },
  ),
  ...group("web", ["POSTHOG_HOST", "SITE_POSTHOG_KEY", "ANDROID_CERT_SHA256"], {
    manual: true,
  }),
  ...group(
    "android",
    [
      "ANDROID_KEYSTORE_BASE64",
      "ANDROID_KEYSTORE_PASSWORD",
      "ANDROID_KEY_ALIAS",
      "ANDROID_KEY_PASSWORD",
      "ANDROID_DEFAULT_SERVER_URL",
      "ANDROID_APP_LINK_HOST",
    ],
    { envs: PROD },
  ),
  ...group(
    "android",
    ["ANDROID_GOOGLE_SERVICES_JSON", "ANDROID_GOOGLE_WEB_CLIENT_ID"],
    { envs: ["dev", "prod"] },
  ),
  ...group(
    "stores",
    [
      "PLAY_SERVICE_ACCOUNT_JSON",
      "CHROME_WEBSTORE_CLIENT_ID",
      "CHROME_WEBSTORE_CLIENT_SECRET",
      "CHROME_WEBSTORE_REFRESH_TOKEN",
      "AMO_JWT_ISSUER",
      "AMO_JWT_SECRET",
      "STORE_REVIEWER_EMAIL",
      "STORE_REVIEWER_PASSWORD",
    ],
    { envs: PROD, optional: true },
  ),
  ...group("ops", ["BENCH_ACCOUNT_EMAIL", "BENCH_ACCOUNT_PASSWORD"], {
    envs: PROD,
    optional: true,
  }),
  ...group(
    "prototype",
    ["TELEGRAM_BOT_TOKEN", "TELEGRAM_ALLOWED_USER_ID", "ANTHROPIC_API_KEY"],
    { envs: DEV, optional: true },
  ),
];

export const keysFor = (env: Env): Key[] =>
  KEYS.filter((key) => key.envs.includes(env));

export const foldersFor = (env: Env): string[] => [
  ...new Set(keysFor(env).map((key) => key.folder)),
];
