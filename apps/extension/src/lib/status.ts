import type { ItemStatus } from "./poll";

const LINES: Record<ItemStatus, string> = {
  queued: "Saved",
  fetching: "Saved",
  processing: "Saved",
  ready: "Saved",
  blocked: "Saved. Couldn't fetch the video, so the caption was kept.",
  over_quota:
    "Saved. Over this month's limit; it will be processed after an upgrade or next month.",
  failed: "Saved the link, but processing failed.",
  needs_retry: "Saved the link; processing will be retried.",
};

export const statusLine = (s: ItemStatus): string => LINES[s];

const DAY = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "long" });

export const duplicateLine = (savedAt: string): string =>
  `You saved this on ${DAY.format(new Date(savedAt))}`;
