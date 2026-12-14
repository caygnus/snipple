import type { components } from "@snipple/api-client";
import { unwrap } from "#lib/api-error.ts";
import type { Runtime } from "#lib/runtime.ts";
import { safeHref } from "#lib/safe-href.ts";

type ItemDetail = components["schemas"]["ItemDetail"];
type ItemCard = components["schemas"]["ItemCard"];

const IN_FLIGHT = new Set<ItemDetail["status"]>([
  "queued",
  "fetching",
  "processing",
]);

export const itemRefetchInterval = (
  item: ItemDetail | undefined,
): number | false => (item && IN_FLIGHT.has(item.status) ? 5000 : false);

export const sourceMeta = (item: ItemDetail): string | undefined =>
  [item.subtype, item.community, item.site_name].filter(Boolean).join(" · ") ||
  undefined;

export const linkCardView = (
  item: ItemDetail,
): { title?: string; description?: string; href?: string } | undefined =>
  item.card && {
    title: item.card.title,
    description: item.card.description,
    href: safeHref(item.card.url),
  };

type PostRef = components["schemas"]["PostRef"];
interface QuoteView {
  label: "Quoting" | "Replying to";
  handle?: string;
  text?: string;
  href?: string;
}

const quoteView = (label: QuoteView["label"], ref: PostRef): QuoteView => ({
  label,
  handle: ref.author?.handle,
  text: ref.text ?? ref.title,
  href: safeHref(ref.url),
});

export const quoteViews = (item: ItemDetail): QuoteView[] => [
  ...(item.quote ? [quoteView("Quoting", item.quote)] : []),
  ...(item.in_reply_to ? [quoteView("Replying to", item.in_reply_to)] : []),
];

export const getItem = async (rt: Runtime, id: string): Promise<ItemDetail> =>
  unwrap(rt.api.GET("/v1/items/{id}", { params: { path: { id } } }));

export const openItem = async (
  rt: Runtime,
  id: string,
): Promise<components["schemas"]["OpenItemOutputBody"]> =>
  unwrap(rt.api.POST("/v1/items/{id}/open", { params: { path: { id } } }));

export const saveNote = async (
  rt: Runtime,
  id: string,
  note: string,
): Promise<ItemCard> =>
  unwrap(
    rt.api.PATCH("/v1/items/{id}", {
      params: { path: { id } },
      body: { note },
    }),
  );
