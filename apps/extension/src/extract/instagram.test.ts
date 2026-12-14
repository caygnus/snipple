// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";
import { load } from "./fixture";
import { extract } from "./index";

describe("instagram", () => {
  it("reads the post fixture", () => {
    const { doc, loc } = load("instagram", "post");
    const c = extract(doc, loc);
    expect(c).toMatchObject({
      isPost: true,
      platform: "instagram",
      externalId: "C1a2B3c4D5e",
      kind: "video",
      text: "Fixture caption for C1a2B3c4D5e. Invented text.",
      author: {
        name: "Fixture Author",
        handle: "fixture_author",
        url: "https://www.instagram.com/fixture_author/",
      },
      thumbnailUrl: "https://scontent.cdninstagram.com/v/fixture-cover.jpg",
      media: [
        {
          kind: "audio",
          url: "https://scontent.cdninstagram.com/v/fixture-audio.mp4",
        },
        {
          kind: "video",
          url: "https://scontent.cdninstagram.com/v/fixture-video.mp4",
        },
      ],
    });
    expect(c.publishedAt).toBe("2026-12-11T14:40:00.000Z");
    expect(c).not.toHaveProperty("summary");
    expect(c).not.toHaveProperty("siteName");
    expect(c).not.toHaveProperty("language");
    expect(c).not.toHaveProperty("title");
  });

  it("treats /reels/<code> as a video and /p/<code> as a post", () => {
    const { doc } = load("instagram", "post");
    const reels = extract(
      doc,
      new URL("https://www.instagram.com/reels/C1a2B3c4D5e/"),
    );
    expect(reels).toMatchObject({ kind: "video", externalId: "C1a2B3c4D5e" });
    const p = extract(doc, new URL("https://www.instagram.com/p/C1a2B3c4D5e/"));
    expect(p).toMatchObject({ kind: "post", externalId: "C1a2B3c4D5e" });
  });

  it("returns the url only for the feed", () => {
    const { doc, loc } = load("instagram", "feed");
    expect(extract(doc, loc)).toEqual({ url: loc.href, isPost: false });
  });

  it("ignores embedded JSON whose id differs from the URL", () => {
    const { doc, loc } = load("instagram", "stale");
    const c = extract(doc, loc);
    expect(c.externalId).toBe("C9z8Y7x6W5v");
    expect(c.text).toBe("Fixture caption for C9z8Y7x6W5v. Invented text.");
    expect(c.media).toBeUndefined();
  });

  it("falls back to the page when the embedded JSON is missing", () => {
    const { doc, loc } = load("instagram", "stale");
    for (const s of doc.querySelectorAll("script")) s.remove();
    for (const m of doc.querySelectorAll("meta[property^='og:']")) m.remove();
    const c = extract(doc, loc);
    expect(c.text).toBe("Fixture caption for C9z8Y7x6W5v. Invented text.");
    expect(c.author?.handle).toBe("fixture_author");
  });
});
