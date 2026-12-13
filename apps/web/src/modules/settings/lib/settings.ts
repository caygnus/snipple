import type { components } from "@snipple/api-client";

type TelegramLinkCode = components["schemas"]["TelegramLinkCode"];
type Usage = components["schemas"]["Usage"];

export const DAYS = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
] as const;

const hour = new Intl.DateTimeFormat(undefined, { hour: "numeric" });

export const hourLabel = (h: number): string =>
  hour.format(new Date(2000, 0, 1, h));

export const browserTimezone = (): string =>
  new Intl.DateTimeFormat().resolvedOptions().timeZone;

export const timezoneOptions = (current: string): string[] => {
  const zones = Intl.supportedValuesOf("timeZone");
  return zones.includes(current) ? zones : [...zones, current];
};

export const telegramPollInterval = (
  code: TelegramLinkCode | null,
  linked: boolean,
  now: number,
): number | false =>
  code && !linked && Date.parse(code.expires_at) > now ? 3000 : false;

const count = (used: number, limit: number, unit = "") =>
  limit < 0 ? `${used}${unit} (unlimited)` : `${used} of ${limit}${unit}`;

export const usageRows = (u: Usage): { label: string; text: string }[] => {
  return [
    { label: "Saves", text: count(u.saves, u.limits.saves) },
    {
      label: "Audio",
      text: count(
        Math.ceil(u.audio_seconds / 60),
        u.limits.audio_seconds < 0 ? -1 : u.limits.audio_seconds / 60,
        " min",
      ),
    },
    { label: "Asks", text: count(u.asks, u.limits.asks) },
  ];
};

export const switchClass =
  "relative h-7 w-12 shrink-0 cursor-pointer appearance-none rounded-full border border-line bg-line transition-colors checked:bg-action-primary-bg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring disabled:opacity-50 after:absolute after:left-0.5 after:top-0.5 after:size-5 after:rounded-full after:bg-surface-raised after:transition-transform checked:after:translate-x-5";
