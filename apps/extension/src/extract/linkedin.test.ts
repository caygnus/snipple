// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";
import { load } from "./fixtures/load";
import { extract } from "./index";

const TEXT = "Fixture post body. Invented text.";

describe("linkedin extractor", () => {
  it("reads the post at a feed update url", () => {
    const { doc, loc } = load("linkedin", "post");
    const c = extract(doc, loc);
    expect(c).toMatchObject({
      isPost: true,
      platform: "linkedin",
      text: TEXT,
      externalId: "urn:li:activity:7123456789012345678",
      kind: "post",
      author: {
        name: "Fixture Author",
        handle: "fixture_author",
        url: "https://www.linkedin.com/in/fixture_author",
      },
      publishedAt: "2026-12-11T21:21:28.951Z",
      media: [
        {
          kind: "video",
          url: "https://dms.licdn.com/playlist/vid/v2/FIXTURE/mp4-640p-30fp-crf28/fixture.mp4",
        },
      ],
    });
    expect(c.textPartial).toBeUndefined();
    expect(c.summary).toBeUndefined();
    expect(c.siteName).toBeUndefined();
    expect(c.language).toBeUndefined();
  });

  it.each(["ugcPost", "share"])("keeps the %s urn from the url", (kind) => {
    const urn = `urn:li:${kind}:7123456789012345678`;
    const { doc, loc } = load(
      "linkedin",
      "post",
      `https://www.linkedin.com/feed/update/${urn}/`,
    );
    expect(extract(doc, loc).externalId).toBe(urn);
  });

  it("reads the activity id from a public /posts/ url", () => {
    const { doc, loc } = load(
      "linkedin",
      "post",
      "https://www.linkedin.com/posts/fixture_author_fixture-activity-7123456789012345678-AbCd",
    );
    expect(extract(doc, loc).externalId).toBe(
      "urn:li:activity:7123456789012345678",
    );
  });

  it("returns only isPost false on the feed", () => {
    const { doc, loc } = load("linkedin", "feed");
    expect(extract(doc, loc)).toEqual({ url: loc.href, isPost: false });
  });

  it("ignores embedded JSON whose id differs from the URL", () => {
    const { doc, loc } = load(
      "linkedin",
      "post",
      "https://www.linkedin.com/feed/update/urn:li:activity:7999999999999999999/",
    );
    doc.querySelector("article time")?.removeAttribute("datetime");
    expect(extract(doc, loc).publishedAt).toBeUndefined();
  });
});
