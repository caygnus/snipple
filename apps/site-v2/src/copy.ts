import { links } from "./links";

export const headline = "Remember what they said? That's enough to find it.";
export const signoff = "Saving is easy. Finding is Snipple.";
export const second = "One search for every app you save from.";
export const formats =
  "Reels, TikToks, YouTube videos, Reddit threads, posts and articles.";
export const apps = [
  "Instagram",
  "TikTok",
  "YouTube",
  "Reddit",
  "X",
  "LinkedIn",
  "Medium",
  "any web page",
];

export const faq = [
  [
    "Which apps does it work with?",
    "Any app you can share a link from: Instagram, TikTok, YouTube, Reddit, X, LinkedIn, Medium and any web page.",
  ],
  [
    "Do you need my Instagram or TikTok login?",
    "No. We never ask for a password. Old saves come from the data export each app gives you.",
  ],
  [
    "What happens when I hit the free limit?",
    "Your save is still saved. Only the transcript waits until your plan resets, or you can move to Snipple Plus.",
  ],
  [
    "What if the post gets deleted?",
    "Your notes about it stay: the summary and what was said. Snipple keeps a link, not a copy of the video.",
  ],
  [
    "Is there an iPhone app?",
    "Not yet. On iPhone, share links to the Snipple Telegram bot and find them in the web app.",
  ],
  [
    "Can I leave?",
    "Yes. Export everything in one tap, then delete your account. It's open source, so you can also run it yourself.",
  ],
] as const;

export const trust = [
  [
    "No passwords",
    "Old saves come in through the data export each app gives you. Snipple never logs in as you.",
  ],
  [
    "No lock-in",
    "Export everything as JSON or CSV in one tap, and delete your account whenever you like.",
  ],
  [
    "Open source",
    "Read how it works, or run the whole thing on your own server. AGPL-3.0.",
  ],
] as const;
export const trustNote =
  "Private by default. Snipple keeps a link to each post and its own notes, not a copy of the video.";

export const planCtas: Record<
  string,
  { label: string; href: string | undefined }
> = {
  Free: { label: "Get it on Google Play", href: links.playStore },
  "Snipple Plus": { label: "Get Snipple Plus", href: links.appUrl },
  "Self-host": { label: "Read the self-host guide", href: "/docs/self-host" },
};

export const footerColumns: [string, [string, string | undefined][]][] = [
  [
    "Product",
    [
      ["How it works", "/#how"],
      ["Pricing", "/pricing"],
      ["Android app", links.playStore],
      ["Chrome extension", links.chromeExtension],
      ["Firefox extension", links.firefoxExtension],
      ["Web app", links.appUrl],
    ],
  ],
  [
    "Learn",
    [
      ["Docs", "/docs"],
      ["Self-host guide", "/docs/self-host"],
      ["Blog", "/blog"],
      ["Questions", "/docs/faq"],
      ["Source code", links.github],
    ],
  ],
  [
    "Snipple",
    [
      ["Privacy", links.privacy],
      ["Delete account", links.deleteAccount],
      ["Made by Caygnus", links.studio],
    ],
  ],
];
