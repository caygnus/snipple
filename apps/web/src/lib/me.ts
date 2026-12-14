import type { components } from "@snipple/api-client";
import { unwrap } from "./api-error";
import type { Runtime } from "./runtime";

export type Me = components["schemas"]["Me"];

export const meQuery = (rt: Runtime) => ({
  queryKey: ["me"] as const,
  queryFn: async () => unwrap(rt.api.GET("/v1/me")),
});

export const updateMe = async (
  rt: Runtime,
  body: components["schemas"]["UpdateMeInputBody"],
): Promise<Me> => unwrap(rt.api.PATCH("/v1/me", { body }));
