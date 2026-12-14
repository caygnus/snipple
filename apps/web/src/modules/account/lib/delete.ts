import type { Runtime } from "#lib/runtime.ts";
import { ApiError, errorMessage, unwrap } from "#lib/api-error.ts";

export type DeleteStep =
  | "signed-out"
  | "export"
  | "confirm"
  | "deleting"
  | "done"
  | "error";

export const canDelete = (typed: string): boolean => typed.trim() === "DELETE";

export const deleteErrorMessage = (e: unknown): string =>
  e instanceof ApiError && e.status === 502
    ? "We couldn't finish deleting your account. Nothing is half-deleted on your side; try again in a minute."
    : errorMessage(e);

export const deleteMe = async (rt: Runtime): Promise<void> =>
  unwrap(rt.api.POST("/v1/me/delete", { body: { confirm: "DELETE" } }));
