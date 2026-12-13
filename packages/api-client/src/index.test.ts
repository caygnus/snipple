import { expect, test } from "vitest";
import { createApiClient } from "./index";

/** Resolves on the next tick, like a real token store. */
const later = async <T>(value: T): Promise<T> => {
  await Promise.resolve();
  return value;
};

/** A token getter that resolves on a later tick, like a real token store. */
const token = (value: string | null) => async (): Promise<string | null> =>
  later(value);

const capture = (): { fetch: typeof fetch; seen: Request[] } => {
  const seen: Request[] = [];
  const stub = async (input: Request): Promise<Response> => {
    seen.push(input);
    return later(
      new Response("{}", {
        status: 200,
        headers: { "content-type": "application/json" },
      }),
    );
  };
  return { fetch: stub as unknown as typeof fetch, seen };
};

test("adds bearer header when a token exists", async () => {
  const { fetch, seen } = capture();
  const client = createApiClient("https://api.test", token("tok"), fetch);

  await client.GET("/v1/me");

  expect(seen[0]?.headers.get("Authorization")).toBe("Bearer tok");
});

test("omits header when getter returns null", async () => {
  const { fetch, seen } = capture();
  const client = createApiClient("https://api.test", token(null), fetch);

  await client.GET("/v1/me");

  expect(seen[0]?.headers.has("Authorization")).toBe(false);
});
