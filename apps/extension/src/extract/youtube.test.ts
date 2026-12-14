// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";
import { load } from "./fixture";
import { extract } from "./index";

describe("youtube", () => {
  it("reads the post fixture", () => {
    const { doc, loc } = load("youtube", "post");
    const c = extract(doc, loc);
    expect(c).toMatchObject({
      isPost: true,
      platform: "youtube",
      externalId: "dQw4w9WgXcQ",
      kind: "video",
      title: "Fixture title for dQw4w9WgXcQ",
      text: "Fixture description for dQw4w9WgXcQ. Invented text.",
      author: {
        name: "Fixture Author",
        handle: "fixture_author",
        url: "https://www.youtube.com/@fixture_author",
      },
      thumbnailUrl: "https://i.ytimg.com/vi/dQw4w9WgXcQ/maxresdefault.jpg",
    });
    expect(c.publishedAt).toBe("2026-12-11T13:00:00.000Z");
    expect(c).not.toHaveProperty("media");
    expect(c).not.toHaveProperty("summary");
    expect(c).not.toHaveProperty("siteName");
    expect(c).not.toHaveProperty("language");
  });

  it("takes the id from youtu.be and /shorts/ URLs", () => {
    const { doc } = load("youtube", "post");
    for (const u of [
      "https://youtu.be/dQw4w9WgXcQ",
      "https://www.youtube.com/shorts/dQw4w9WgXcQ",
    ]) {
      expect(extract(doc, new URL(u))).toMatchObject({
        externalId: "dQw4w9WgXcQ",
        kind: "video",
      });
    }
  });

  it("returns the url only for the feed", () => {
    const { doc, loc } = load("youtube", "feed");
    expect(extract(doc, loc)).toEqual({ url: loc.href, isPost: false });
  });

  it("ignores embedded JSON whose id differs from the URL", () => {
    const { doc, loc } = load("youtube", "stale");
    const c = extract(doc, loc);
    expect(c.externalId).toBe("aBcDeFgHiJk");
    expect(c.title).toBe("Fixture title for aBcDeFgHiJk");
    expect(c.text).toBe("Fixture description for aBcDeFgHiJk. Invented text.");
    expect(c.publishedAt).toBeUndefined();
    expect(c.media).toBeUndefined();
  });
});
