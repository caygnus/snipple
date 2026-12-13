import type { components } from "@snipple/api-client";

type Status = components["schemas"]["ItemCard"]["status"];

const LINES: Record<Exclude<Status, "ready">, string> = {
  queued: "Processing…",
  fetching: "Processing…",
  processing: "Processing…",
  over_quota: "Waiting: monthly limit reached",
  blocked: "Couldn't fetch the post; saved with its text",
  failed: "Couldn't process",
  needs_retry: "Will retry",
};

export const statusLine = (status: Status): string | undefined =>
  status === "ready" ? undefined : LINES[status];
