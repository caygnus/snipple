export interface DocLink {
  slug?: string;
  title: string;
  body: string;
}
export interface DocGroup {
  title: string;
  icon: "find" | "clients" | "imp";
  items: DocLink[];
}

export const docGroups: DocGroup[] = [
  {
    title: "Start here",
    icon: "find",
    items: [
      {
        slug: "faq",
        title: "Questions",
        body: "Which apps it works with, what it costs, and what it never asks for.",
      },
      {
        title: "Save from any app",
        body: "Share to Snipple, pin it in your share menu, and add a note.",
      },
      {
        title: "Bring in your old saves",
        body: "Ask Instagram, TikTok, YouTube or LinkedIn for your data, then hand the file over.",
      },
    ],
  },
  {
    title: "Apps",
    icon: "clients",
    items: [
      {
        title: "Android",
        body: "Find, folders, reminders and the weekly roundup.",
      },
      {
        title: "Browser extension",
        body: "Save the page you're on from Chrome or Firefox.",
      },
      {
        title: "Telegram",
        body: "Forward a link to the bot to save it, and find from the chat.",
      },
      {
        title: "Claude and ChatGPT",
        body: "Add Snipple as a connector and search your saves from a chat.",
      },
    ],
  },
  {
    title: "Run it yourself",
    icon: "imp",
    items: [
      {
        slug: "self-host",
        title: "Self-host Snipple",
        body: "Run the whole stack on your own server with Docker Compose.",
      },
      {
        title: "Settings",
        body: "Every setting, what it does and its default.",
      },
      {
        title: "Updating",
        body: "Move to a new release without losing a save.",
      },
    ],
  },
];
