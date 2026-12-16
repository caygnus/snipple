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
      "100 saves a month",
      "1 hour of listening a month",
      "30 questions a month",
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

export const compare: { row: string; values: [string, string] }[] = [
  {
    row: "Price",
    values: ["Nothing to pay", "Free, on your server"],
  },
  { row: "Saves a month", values: ["100", "Unlimited"] },
  { row: "Listening a month", values: ["1 hour", "No quota"] },
  { row: "Questions a month", values: ["30", "No quota"] },
  {
    row: "Over the limit",
    values: ["Only the transcript waits", "Only your daily spend cap applies"],
  },
];
