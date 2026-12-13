import type { components } from "@snipple/api-client";
import { safeHref } from "#lib/safe-href.ts";

type ItemCard = components["schemas"]["ItemCard"];

export const thumbView = (
  card: ItemCard,
  revealed: boolean,
): { src?: string; blurred: boolean; sensitiveLabel: boolean } => {
  const hidden = card.sensitive && !revealed;
  return {
    src: safeHref(card.thumbnail_url),
    blurred: hidden,
    sensitiveLabel: hidden,
  };
};
