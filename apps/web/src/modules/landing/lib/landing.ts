import type { Session } from "@supabase/supabase-js";
import { safeHref } from "#lib/safe-href.ts";

export const LANDING_COPY = {
  line: "Saving is easy. Finding is Snipple.",
  explanation: "Your saves, searchable by what you remember.",
  quote: {
    search: "that pasta place near the station",
    parts: [
      { text: "This tiny " },
      { text: "pasta place", mark: true },
      { text: " right near the " },
      { text: "station", mark: true },
      { text: " makes everything fresh." },
    ],
    when: "Said at 0:42",
  },
  steps: [
    {
      title: "Save in one tap",
      text: "Share any reel, TikTok, YouTube video or post to Snipple from your share menu.",
    },
    {
      title: "It listens, so search finds what was said",
      text: "When you save something, Snipple listens to the video, not just the caption.",
    },
    {
      title: "Find it by what you remember",
      text: "Type a scrap: a place, a dish, something someone said, roughly when you saved it.",
    },
  ],
  play: "Get it on Google Play",
  signIn: "Sign in",
  openSource: {
    title: "Open source",
    text: "Anyone can read how Snipple works at ",
    linkText: "github.com/omkar273/snipple",
    href: "https://github.com/omkar273/snipple",
  },
} as const;

export type RootView = "landing" | "find";

export const rootView = (session: Session | null): RootView =>
  session ? "find" : "landing";

export const playHref = (
  playUrl: string | null | undefined,
): string | undefined => safeHref(playUrl);
