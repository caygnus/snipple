// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";
import { load } from "./fixtures/load";
import { extract } from "./index";

describe("reddit extractor", () => {
  it("reads the post", () => {
    const { doc, loc } = load("reddit", "post");
    const c = extract(doc, loc);
    expect(c).toMatchObject({
      isPost: true,
      platform: "reddit",
      title: "Fixture title",
      text: "Fixture self text. Invented text.",
      externalId: "t3_1abcde",
      kind: "post",
      author: {
        name: "fixture_author",
        handle: "fixture_author",
        url: "https://www.reddit.com/user/fixture_author/",
      },
      publishedAt: "2026-12-11T10:00:00.000Z",
    });
    expect(c.summary).toBeUndefined();
    expect(c.siteName).toBeUndefined();
    expect(c.language).toBeUndefined();
  });

  it("uses t1_<cid> and kind comment for a comment permalink", () => {
    const { doc, loc } = load(
      "reddit",
      "post",
      "https://www.reddit.com/r/cooking/comments/1abcde/fixture_title/k9xyz12/",
    );
    const c = extract(doc, loc);
    expect(c.externalId).toBe("t1_k9xyz12");
    expect(c.kind).toBe("comment");
  });

  it.each([
    "https://redd.it/1abcde",
    "https://old.reddit.com/r/cooking/comments/1abcde/fixture_title/",
  ])("reads the post id from %s", (at) => {
    const { doc, loc } = load("reddit", "post", at);
    expect(extract(doc, loc).externalId).toBe("t3_1abcde");
  });

  it("returns only isPost false on a subreddit listing", () => {
    const { doc, loc } = load("reddit", "feed");
    expect(extract(doc, loc)).toEqual({ url: loc.href, isPost: false });
  });

  it("ignores a post element whose id differs from the URL", () => {
    const { doc, loc } = load(
      "reddit",
      "post",
      "https://www.reddit.com/r/cooking/comments/1zzzzz/other/",
    );
    const c = extract(doc, loc);
    expect(c.externalId).toBe("t3_1zzzzz");
    expect(c.text).toBeUndefined();
    expect(c.author).toBeUndefined();
  });
});
