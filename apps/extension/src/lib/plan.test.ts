import { describe, expect, it } from "vitest";

import { MAX_AUDIO_BYTES } from "./audio";
import { LIMITS } from "./limits";
import type { Capture } from "./messages";
import { planSave, toSaveError } from "./plan";

const cap = (c: Partial<Capture>): Capture => ({
  url: "https://x.com/a/status/1",
  isPost: true,
  ...c,
});
const long = (n: number) => "a".repeat(n);
const blob = (n: number) => new Blob([new Uint8Array(n)]);
const body = (c: Capture, extra = {}) => {
  const p = planSave(c, null, [], extra);
  if (p.kind !== "create") throw new Error("expected create");
  return p.body;
};

describe("planSave", () => {
  it("maps a capture to snake_case and never sends frame, isPost or restricted", () => {
    expect(
      body(
        cap({
          url: "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
          platform: "youtube",
          externalId: "dQw4w9WgXcQ",
          kind: "video",
          title: "T",
          text: "p",
          textPartial: true,
          siteName: "E",
          author: { name: "N", handle: "h", url: "https://youtube.com/@h" },
          publishedAt: "2026-11-02T04:30:00.000Z",
          thumbnailUrl: "https://i.ytimg.com/vi/x/hq.jpg",
          media: [{ kind: "video", url: "https://cdn.test/v.mp4" }],
          frame: "data:image/jpeg;base64,AA",
          restricted: true,
        }),
      ),
    ).toEqual({
      url: "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
      source: "extension",
      platform: "youtube",
      external_id: "dQw4w9WgXcQ",
      kind: "video",
      title: "T",
      text: "p",
      text_partial: true,
      site_name: "E",
      author: { name: "N", handle: "h", url: "https://youtube.com/@h" },
      published_at: "2026-11-02T04:30:00.000Z",
      thumbnail_url: "https://i.ytimg.com/vi/x/hq.jpg",
      media: [{ kind: "video", url: "https://cdn.test/v.mp4" }],
    });
  });

  it("applies limits so one long field cannot fail the save", () => {
    const b = body(
      cap({
        title: long(600),
        author: { name: long(400), handle: long(150) },
        externalId: long(201),
        thumbnailUrl: `https://x.test/${long(2049)}`,
        language: long(36),
        media: [
          { kind: "image", url: `https://x.test/${long(2049)}` },
          { kind: "image", url: "https://x.test/ok.jpg" },
        ],
      }),
    );
    expect(b.title).toHaveLength(LIMITS.title);
    expect(b.author?.name).toHaveLength(LIMITS.authorName);
    expect(b.author?.handle).toHaveLength(LIMITS.authorHandle);
    expect(b).not.toHaveProperty("external_id");
    expect(b).not.toHaveProperty("thumbnail_url");
    expect(b).not.toHaveProperty("language");
    expect(b.media).toEqual([{ kind: "image", url: "https://x.test/ok.jpg" }]);
  });

  it("caps media hints at five", () => {
    const media = Array.from({ length: 8 }, (_, n) => ({
      kind: "image" as const,
      url: `https://x.test/${n}`,
    }));
    expect(body(cap({ media })).media).toHaveLength(LIMITS.mediaHints);
  });

  it("throws when the url cannot fit", () => {
    expect(() =>
      planSave(
        cap({ url: `https://x.test/${"a".repeat(2100)}` }),
        null,
        [],
        {},
      ),
    ).toThrow();
  });

  it("leaves out empty strings and empty objects, and passes note and collection through", () => {
    const b = body(cap({ text: "", author: {} }), {
      note: "n",
      collectionId: "c1",
    });
    expect(b).not.toHaveProperty("text");
    expect(b).not.toHaveProperty("author");
    expect(b.note).toBe("n");
    expect(b.collection_id).toBe("c1");
  });

  it("uploads with audio and frames, same meta as create", () => {
    const c = cap({
      platform: "x",
      media: [{ kind: "audio", url: "https://cdn.test/a.m4a" }],
    });
    const p = planSave(c, blob(1024), [blob(10)], {});
    expect(p.kind).toBe("upload");
    if (p.kind === "upload") {
      expect(p.frames).toHaveLength(1);
      expect(p.meta).toEqual(body(c));
    }
  });

  it("drops frames without audio", () => {
    expect(planSave(cap({}), null, [blob(10)], {}).kind).toBe("create");
  });

  it("drops audio over the cap and frames over 5 MB", () => {
    expect(planSave(cap({}), blob(MAX_AUDIO_BYTES + 1), [], {}).kind).toBe(
      "create",
    );
    const p = planSave(
      cap({}),
      blob(10),
      [blob(LIMITS.frameBytes + 1), blob(10)],
      {},
    );
    expect(p.kind === "upload" && p.frames.length).toBe(1);
  });
});

describe("toSaveError", () => {
  it("branches on status", () => {
    expect(toSaveError(401)).toBe("signed_out");
    expect(toSaveError(429)).toBe("rate_limited");
    for (const s of [400, 403, 404, 409, 413, 415, 422])
      expect(toSaveError(s)).toBe("rejected");
    for (const s of [500, 502, 503])
      expect(toSaveError(s)).toBe("server_error");
    expect(toSaveError("network")).toBe("server_unreachable");
  });
});
