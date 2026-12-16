import { describe, expect, it } from "vitest";

import { AUDIO_VERDICT, audioHint, wantsAudio } from "./audio";
import type { Capture } from "./messages";

const cap = (c: Partial<Capture>): Capture => ({
  url: "https://x.test/p",
  isPost: true,
  ...c,
});
const a = { kind: "audio", url: "https://cdn.test/a.m4a" } as const;
const v = { kind: "video", url: "https://cdn.test/v.mp4" } as const;
const i = { kind: "image", url: "https://cdn.test/i.jpg" } as const;

describe("audio rule", () => {
  it("audio hint prefers audio over video", () => {
    expect(audioHint(cap({ media: [i, v, a] }))).toBe(a.url);
    expect(audioHint(cap({ media: [i, v] }))).toBe(v.url);
    expect(audioHint(cap({ media: [i] }))).toBeUndefined();
  });

  it("wants audio only where the verdict allows and a hint exists", () => {
    for (const [platform, verdict] of Object.entries(AUDIO_VERDICT)) {
      expect(wantsAudio(cap({ platform, media: [a] }))).toBe(verdict !== "no");
      expect(wantsAudio(cap({ platform }))).toBe(false);
    }
    expect(wantsAudio(cap({ media: [v] }))).toBe(false);
    expect(wantsAudio(cap({ platform: "mastodon", media: [v] }))).toBe(false);
  });
});
