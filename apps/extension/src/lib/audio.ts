import { LIMITS } from "./limits";
import type { Capture } from "./messages";

export const AUDIO_VERDICT = {
  instagram: "hard load only",
  tiktok: "no",
  youtube: "no",
  linkedin: "yes",
  x: "no",
  reddit: "no",
  web: "no",
} as const;
export const MAX_SCRIPT_RESULT_CHARS = 35000000; // smaller of Chrome and Firefox, Step 3

export const MAX_AUDIO_BYTES = Math.min(
  LIMITS.audioBytes,
  Math.floor((MAX_SCRIPT_RESULT_CHARS * 3) / 4),
);

export const audioHint = (c: Capture): string | undefined =>
  (
    c.media?.find((m) => m.kind === "audio") ??
    c.media?.find((m) => m.kind === "video")
  )?.url;

export const wantsAudio = (c: Capture): boolean => {
  const verdict: string | undefined = (AUDIO_VERDICT as Record<string, string>)[
    c.platform ?? "web"
  ];
  return (verdict ?? "no") !== "no" && audioHint(c) !== undefined;
};
