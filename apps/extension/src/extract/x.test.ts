// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";
import { load } from "./fixtures/load";
import { extract } from "./index";

describe("x extractor", () => {
  it("reads the tweet", () => {
    const { doc, loc } = load("x", "post");
    const c = extract(doc, loc);
    expect(c).toMatchObject({
      isPost: true,
      platform: "x",
      text: "Fixture post. Invented text.",
      externalId: "1790000000000000000",
      kind: "post",
      author: {
        name: "Fixture Author",
        handle: "fixture_author",
        url: "https://x.com/fixture_author",
      },
      publishedAt: "2026-12-11T10:00:00.000Z",
    });
    expect(c.media).toBeUndefined();
    expect(c.summary).toBeUndefined();
    expect(c.siteName).toBeUndefined();
    expect(c.language).toBeUndefined();
  });

  it("skips a reply and reads the tweet whose link carries the url id", () => {
    const { doc, loc } = load("x", "post");
    const html = doc.body.innerHTML;
    const reply = html
      .replace("Fixture post. Invented text.", "A reply")
      .replace(/status\/1790000000000000000/g, "status/1790000000000000009");
    doc.body.innerHTML = reply + html;
    expect(extract(doc, loc).text).toBe("Fixture post. Invented text.");
  });

  it("returns only isPost false on the timeline", () => {
    const { doc, loc } = load("x", "feed");
    expect(extract(doc, loc)).toEqual({ url: loc.href, isPost: false });
  });
});
