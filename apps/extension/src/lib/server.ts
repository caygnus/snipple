import type { components } from "@snipple/api-client";

type ServerConfig = components["schemas"]["ServerConfig"];

export interface ServerSettings {
  baseUrl: string;
  config: ServerConfig;
}

export type ServerErrorCode =
  | "invalid"
  | "insecure"
  | "unreachable"
  | "not_snipple";

export class ServerError extends Error {
  constructor(public code: ServerErrorCode) {
    super(code);
    this.name = "ServerError";
  }
}

const envUrl: unknown = import.meta.env.WXT_DEFAULT_SERVER_URL;
export const DEFAULT_SERVER_URL =
  typeof envUrl === "string" && envUrl ? envUrl : "http://localhost:8080";

const PLAIN_HTTP_HOSTS = new Set(["localhost", "127.0.0.1"]);

export const normalizeServerUrl = (input: string): string => {
  const text = input.trim();
  const withScheme = /^[a-z][a-z0-9+.-]*:/i.test(text)
    ? text
    : `https://${text}`;
  let url: URL;
  try {
    url = new URL(withScheme);
  } catch {
    throw new ServerError("invalid");
  }
  if (url.protocol === "http:") {
    if (!PLAIN_HTTP_HOSTS.has(url.hostname)) throw new ServerError("insecure");
  } else if (url.protocol !== "https:") {
    throw new ServerError("invalid");
  }
  return url.origin;
};

const isServerConfig = (body: unknown): body is ServerConfig =>
  typeof body === "object" &&
  body !== null &&
  "supabase_url" in body &&
  typeof body.supabase_url === "string";

const fetchConfig = async (baseUrl: string): Promise<ServerConfig> => {
  let res: Response;
  try {
    res = await fetch(`${baseUrl}/v1/config`, {
      headers: { Accept: "application/json" },
    });
  } catch {
    throw new ServerError("unreachable");
  }
  let body: unknown;
  try {
    body = await res.json();
  } catch {
    throw new ServerError("not_snipple");
  }
  if (!res.ok || !isServerConfig(body)) throw new ServerError("not_snipple");
  return body;
};

const server = storage.defineItem<ServerSettings | null>("local:server", {
  fallback: null,
});

export const connectServer = async (input: string): Promise<ServerSettings> => {
  const baseUrl = normalizeServerUrl(input);
  const settings = { baseUrl, config: await fetchConfig(baseUrl) };
  await server.setValue(settings);
  return settings;
};

export const getServer = async (): Promise<ServerSettings | null> =>
  server.getValue();

export const ensureServer = async (): Promise<ServerSettings> =>
  (await getServer()) ?? connectServer(DEFAULT_SERVER_URL);
