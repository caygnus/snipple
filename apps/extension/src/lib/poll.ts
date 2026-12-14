import type { Schemas } from "@snipple/api-client";

export type ItemDetail = Schemas["ItemDetail"];
export type ItemStatus = ItemDetail["status"];

export const FINAL: ItemStatus[] = [
  "ready",
  "failed",
  "needs_retry",
  "over_quota",
  "blocked",
];

export const pollItem = async (
  get: (id: string) => Promise<ItemDetail>,
  id: string,
  { intervalMs = 2000, timeoutMs = 180000 } = {},
): Promise<{ item: ItemDetail; timedOut: boolean }> => {
  const end = Date.now() + timeoutMs;
  for (;;) {
    const item = await get(id);
    if (FINAL.includes(item.status)) return { item, timedOut: false };
    if (Date.now() + intervalMs > end) return { item, timedOut: true };
    await new Promise((resolve) => setTimeout(resolve, intervalMs));
  }
};
