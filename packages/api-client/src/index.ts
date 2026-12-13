import createClient, { type Middleware } from "openapi-fetch";
import type { components, paths } from "./schema";

export type { components, paths };
export type Schemas = components["schemas"];

/**
 * The typed API client. `getAccessToken` runs per request; Authorization is
 * added only when it returns a token. `fetch` is for tests.
 */
export const createApiClient = (
  baseUrl: string,
  getAccessToken: () => Promise<string | null>,
  fetch?: typeof globalThis.fetch,
) => {
  const client = createClient<paths>({ baseUrl, fetch });

  const auth: Middleware = {
    async onRequest({ request }) {
      const token = await getAccessToken();
      if (token) request.headers.set("Authorization", `Bearer ${token}`);
      return request;
    },
  };
  client.use(auth);

  return client;
};
