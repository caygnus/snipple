import { links } from "./links";

export const headline = "Remember what they said? That's enough to find it.";
export const signoff = "Saving is easy. Finding is Snipple.";
export const second = "One search for every app you save from.";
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
    "Not yet. On iPhone, share links to the Snipple Telegram bot and find them in the web app. Join the waitlist below and we'll email you once when it's ready.",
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

export const vsTitle = "Your Saved tabs keep things. Snipple finds them.";
export const vsRows = [
  "Search all your saves at once",
  "Search by something said in the video",
  "Files saves into folders for you",
  "Works inside Claude and ChatGPT",
  "Keeps what was said after the post is deleted",
  "Brings back what you forgot",
  "Open source, and yours to run",
] as const;

export const assistant = {
  title: "Bring your saves to Claude and ChatGPT.",
  body: "Add Snipple as a connector and ask your assistant about everything you've saved, from any app.",
  steps: [
    [
      "Add the connector",
      "In Claude, ChatGPT or Claude Code, open Connectors and add Snipple as a custom connector.",
    ],
    [
      "Sign in and allow",
      "Sign in with your Snipple account and allow read-only access. No other app's password, ever.",
    ],
    [
      "Ask about your saves",
      "Search your saves, open one, and turn them into a list or a plan.",
    ],
  ],
  flow: ["Your saves", "Snipple connector", "Your assistant"],
  dialog: {
    title: "Add custom connector",
    name: "Snipple",
    button: "Add",
  },
  consent: {
    title: "Claude wants to read your Snipple saves",
    can: ["Search your saves", "Open one save and what was said in it"],
    cannot: "Change or delete anything",
    deny: "Cancel",
    allow: "Allow",
  },
  readOnly:
    "The connector only reads. It can search your saves and open one, never change or delete anything.",
  ask: "Make a shopping list from the pasta reels I saved",
  answer: "From 3 pasta reels you saved:",
  list: [
    "Spaghetti, 500 g",
    "Pecorino and black pepper",
    "A tin of whole tomatoes",
    "A whole head of garlic",
  ],
  sources: [
    ["t9", "Cacio e pepe with three things", "Instagram · said at 0:12"],
    ["t3", "Weeknight tomato pasta, properly", "YouTube · said at 2:07"],
    ["t1", "Garlic oil noodles", "TikTok · said at 0:31"],
  ],
} as const;

export const proof = {
  title: "Tested the way you search.",
  body: "We test search with things people typed from memory, not with the title in front of them. The method and the queries are open, so you can check our work or run it on your own saves.",
  points: [
    [
      "From memory",
      "Every test search is written without looking at the post.",
    ],
    [
      "Two days later",
      "Searches are written at least two days after saving, when the details have faded.",
    ],
    ["In the open", "The protocol, the queries and the code are on GitHub."],
  ],
} as const;

export const waitlist = {
  title: "On iPhone? We'll tell you when it's ready.",
  body: "There's no iPhone app yet. Leave your email and we'll send one message when there is. Until then, save on iPhone through the Telegram bot and find things in the web app.",
  button: "Tell me",
  note: "One email when the iPhone app is ready. Nothing else.",
  done: "Done. We'll email you once, when the iPhone app is ready.",
  invalid: "That email doesn't look right. Check it and try again.",
  failed: "That didn't go through. Try again in a minute.",
} as const;
