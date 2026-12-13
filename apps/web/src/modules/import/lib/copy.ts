import type { components } from "@snipple/api-client";

type Import = components["schemas"]["Import"];

export const SCHEMA_PATH = "/api/schemas/saved-post.v1.json";

export const copy = {
  title: "Bring in your saves",
  intro:
    "Upload the file Instagram, TikTok, YouTube or LinkedIn gives you when you download your data. We never ask for your password.",
  howItWorks:
    "Your saves become searchable within minutes from their captions and titles. We don't transcribe videos or read on-screen text during an import, so big imports stay quick. Open a save to get what was said and shown. Transcribing counts toward your monthly audio minutes.",
  instagramWarning:
    'Pick **All time**. The default, "Last year", leaves out older saves and most of your collections.',
  instagramPace:
    'Posts without a caption in the export are looked up slowly, about 100 an hour, so Instagram doesn\'t block us. They show as "waiting" until then and are still saved.',
  otherApps: `Have saves from somewhere else? Upload a \`snipple.post.v1\` file (a JSON array or one post per line). The format is at \`${SCHEMA_PATH}\` in the Snipple repo.`,
  platforms: [
    {
      slug: "instagram",
      name: "Instagram",
      steps:
        "In Instagram, go to Profile → ☰ → Accounts Center → Your information and permissions → Download your information → Download or transfer information. Pick your account → Some of your information → **Saved**. Choose Download to device, Date range **All time**, Format **JSON**, then Create files. Instagram emails you a link, usually within a day. Upload the .zip here.",
    },
    {
      slug: "tiktok",
      name: "TikTok",
      steps:
        "In TikTok, go to Profile → ☰ → Settings and privacy → Account → Download your data. Choose **JSON**, then Request data. When it's ready (often a few days), download it and upload the file here.",
    },
    {
      slug: "youtube",
      name: "YouTube",
      steps:
        'Go to takeout.google.com → Deselect all → tick **YouTube and YouTube Music** → All YouTube data included → keep only **playlists** → Next step → Create export. Upload the .zip or a single playlist .csv. Each playlist becomes a folder; "Liked videos" is skipped.',
    },
    {
      slug: "linkedin",
      name: "LinkedIn",
      steps:
        "In LinkedIn, go to Me → Settings & Privacy → Data privacy → Get a copy of your data → pick the data files you want → tick **Saved Items** → Request archive. Upload the .zip or Saved Items.csv.",
    },
  ],
};

export const progressLine = (i: Import): string =>
  `${i.searchable} of ${i.total} searchable · ${i.waiting} waiting · ${i.failed} couldn't be fetched`;

export const doneLine = (i: Import): string =>
  i.total === 0
    ? "Nothing new: everything in this file was already saved."
    : `Done. ${i.searchable} saves are searchable.`;

export const STATUS_LABEL: Record<Import["status"], string> = {
  uploaded: "Uploaded",
  parsing: "Reading the file",
  running: "Importing",
  done: "Done",
  failed: "Failed",
};

export type Piece =
  | { kind: "text" | "bold" | "code"; text: string }
  | { kind: "link"; text: string };

export const pieces = (s: string): Piece[] =>
  s
    .split(/(\*\*[^*]+\*\*|`[^`]+`)/)
    .filter(Boolean)
    .map((part): Piece => {
      if (part.startsWith("**"))
        return { kind: "bold", text: part.slice(2, -2) };
      if (part.startsWith("`")) {
        const text = part.slice(1, -1);
        return { kind: text === SCHEMA_PATH ? "link" : "code", text };
      }
      return { kind: "text", text: part };
    });
