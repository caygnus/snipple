// @vitest-environment happy-dom
import { describe, expect, it } from "vitest";
import { load } from "./fixture";
import { extract } from "./index";

describe("tiktok", () => {
  it("reads the post fixture", () => {
    const { doc, loc } = load("tiktok", "post");
    const c = extract(doc, loc);
    expect(c).toMatchObject({
      isPost: true,
      platform: "tiktok",
      externalId: "7301234567890123456",
      kind: "video",
      text: "Fixture caption for 7301234567890123456. Invented text. #fixture",
      author: {
        name: "Fixture Author",
        handle: "fixture_author",
        url: "https://www.tiktok.com/@fixture_author",
      },
      thumbnailUrl: "https://p16-sign.tiktokcdn.com/fixture-cover.jpg",
      media: [
        {
          kind: "audio",
          url: "https://sf16-ies-music.tiktokcdn.com/fixture-audio.mp3",
        },
        {
          kind: "video",
          url: "https://v16-webapp.tiktok.com/fixture-video.mp4",
        },
      ],
    });
    expect(c.publishedAt).toBe("2026-12-11T14:40:00.000Z");
    expect(c).not.toHaveProperty("summary");
    expect(c).not.toHaveProperty("siteName");
    expect(c).not.toHaveProperty("language");
  });

  it("returns the url only for the feed", () => {
    const { doc, loc } = load("tiktok", "feed");
    expect(extract(doc, loc)).toEqual({ url: loc.href, isPost: false });
  });

  it("ignores embedded JSON whose id differs from the URL", () => {
    const { doc, loc } = load("tiktok", "stale");
    const c = extract(doc, loc);
    expect(c.externalId).toBe("7309876543210987654");
    expect(c.text).toBe(
      "Fixture caption for 7309876543210987654. Invented text. #fixture",
    );
    expect(c.media).toBeUndefined();
    expect(c.thumbnailUrl).toBeUndefined();
    expect(c.publishedAt).toBeUndefined();
  });
});
