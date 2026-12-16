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
    blurb: "We run it for you. Free while we're in early access.",
    limits: ["No card", "No monthly limit", "Export and delete any time"],
  },
  {
    name: "Self-host",
    price: "Free, on your server",
    blurb:
      "Run it on your own server. Only the daily spend cap you set applies.",
    limits: ["Unlimited saves", "Your own AI key", "Open source, AGPL-3.0"],
  },
];

export const pricingNote = "No card, no monthly limit.";

export const compare: { row: string; values: [string, string] }[] = [
  { row: "Price", values: ["Nothing to pay", "Free, on your server"] },
  { row: "Monthly limit", values: ["None", "None"] },
  { row: "Runs on", values: ["Our servers", "Your server"] },
  { row: "AI costs", values: ["On us", "Your own AI key"] },
];
