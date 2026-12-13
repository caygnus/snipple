import type { components } from "@snipple/api-client";
import { describe, expect, it } from "vitest";
import { thumbView } from "./thumb.ts";

const card = (
  over: Partial<components["schemas"]["ItemCard"]>,
): components["schemas"]["ItemCard"] => ({
  depth: "full",
  id: "item_1",
  opened_at: null,
  platform: "instagram",
  saved_at: "2026-12-10T10:00:00Z",
  sensitive: false,
  status: "ready",
  tags: null,
  url: "https://example.com/p",
  thumbnail_url: "https://cdn.example.com/t.jpg",
  ...over,
});

describe("thumbView", () => {
  it("shows a normal thumbnail as is", () => {
    expect(thumbView(card({}), false)).toEqual({
      src: "https://cdn.example.com/t.jpg",
      blurred: false,
      sensitiveLabel: false,
    });
  });

  it("blurs and labels a sensitive thumbnail until revealed", () => {
    const sensitive = card({ sensitive: true });
    expect(thumbView(sensitive, false)).toEqual({
      src: "https://cdn.example.com/t.jpg",
      blurred: true,
      sensitiveLabel: true,
    });
    expect(thumbView(sensitive, true)).toEqual({
      src: "https://cdn.example.com/t.jpg",
      blurred: false,
      sensitiveLabel: false,
    });
  });

  it("drops a thumbnail URL that is not http(s)", () => {
    expect(
      thumbView(card({ thumbnail_url: "javascript:alert(1)" }), false).src,
    ).toBeUndefined();
  });
});
