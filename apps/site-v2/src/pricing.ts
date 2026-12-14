export interface Plan {
  name: string;
  price: string;
  blurb: string;
  limits: string[];
}

export const plans: Plan[] = [
  {
    name: "Free",
    price: "Nothing to pay",
    blurb: "A free plan you can actually use.",
    limits: [
      "50 saves a month",
      "30 minutes of listening a month",
      "10 questions a month",
    ],
  },
  {
    name: "Snipple Plus",
    price: "Priced in your local currency",
    blurb: "More saves and more reminders, priced fairly for where you live.",
    limits: [
      "500 saves a month",
      "10 hours of listening a month",
      "200 questions a month",
    ],
  },
  {
    name: "Self-host",
    price: "Free, on your server",
    blurb:
      "Run it on your own server. No quotas; only the daily spend cap you set applies.",
    limits: ["Unlimited saves", "Your own AI key", "Open source, AGPL-3.0"],
  },
];

export const pricingNote =
  "Your saves are never lost. Over the limit, only the transcript waits.";

export const compare: { row: string; values: [string, string, string] }[] = [
  {
    row: "Price",
    values: [
      "Nothing to pay",
      "Priced in your local currency",
      "Free, on your server",
    ],
  },
  { row: "Saves a month", values: ["50", "500", "Unlimited"] },
  { row: "Listening a month", values: ["30 minutes", "10 hours", "No quota"] },
  { row: "Questions a month", values: ["10", "200", "No quota"] },
  {
    row: "Over the limit",
    values: [
      "Only the transcript waits",
      "Only the transcript waits",
      "Only your daily spend cap applies",
    ],
  },
];
