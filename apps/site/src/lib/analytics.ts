import type { PostHog } from "posthog-js";

const ignore = (): null => null;

const clean = (value: string | undefined): string | undefined => {
  const trimmed = value?.trim();
  return trimmed === "" ? undefined : trimmed;
};

const key = clean(import.meta.env.PUBLIC_POSTHOG_KEY);
const host =
  clean(import.meta.env.PUBLIC_POSTHOG_HOST) ?? "https://eu.i.posthog.com";

const CHOICE = "snipple-consent";
type Choice = "accepted" | "declined";

export const analyticsEnabled = Boolean(key);

const readChoice = (): Choice | null => {
  try {
    const value = localStorage.getItem(CHOICE);
    return value === "accepted" || value === "declined" ? value : null;
  } catch {
    return null;
  }
};

const writeChoice = (choice: Choice): void => {
  try {
    localStorage.setItem(CHOICE, choice);
  } catch {
    // storage blocked: the choice is not remembered
  }
};

let loading: Promise<PostHog> | undefined;

const load = async (): Promise<PostHog> => {
  loading ??= import("posthog-js").then(({ default: posthog }) => {
    posthog.init(key ?? "", {
      api_host: host,
      person_profiles: "identified_only",
      capture_pageview: true,
      capture_pageleave: true,
      capture_heatmaps: true,
      autocapture: true,
      mask_all_text: true,
      disable_session_recording: true,
      disable_surveys: true,
      capture_dead_clicks: false,
      cross_subdomain_cookie: false,
    });
    return posthog;
  });
  return loading;
};

const stop = async (): Promise<void> => {
  if (!loading) return;
  (await loading).opt_out_capturing();
  const prefix = `ph_${key}`;
  for (const name of Object.keys(localStorage)) {
    if (name.startsWith(prefix)) localStorage.removeItem(name);
  }
  document.cookie = `${prefix}_posthog=; Max-Age=0; Path=/`;
};

export const initConsent = (): void => {
  const banner = document.querySelector<HTMLElement>("[data-consent]");
  if (!key || !banner) return;

  const show = (open: boolean): void => {
    banner.hidden = !open;
  };
  const choose = (choice: Choice): void => {
    writeChoice(choice);
    show(false);
    const done =
      choice === "accepted" ? load().then((p) => p.opt_in_capturing()) : stop();
    done.catch(ignore);
  };

  banner
    .querySelector("[data-consent-accept]")
    ?.addEventListener("click", () => choose("accepted"));
  banner
    .querySelector("[data-consent-decline]")
    ?.addEventListener("click", () => choose("declined"));
  for (const button of document.querySelectorAll("[data-consent-open]")) {
    button.addEventListener("click", () => {
      show(true);
      banner.querySelector<HTMLElement>("[data-consent-decline]")?.focus();
    });
  }

  const saved = readChoice();
  if (saved === "accepted") load().catch(ignore);
  else if (saved === null) show(true);
};

const INTERNAL_PREFIX = "/app";

export const decorateAppLinks = (): void => {
  const here = new URL(location.href);
  const params = new URLSearchParams();
  const referrer = document.referrer ? new URL(document.referrer) : null;
  const source =
    here.searchParams.get("utm_source") ??
    (referrer && referrer.host !== here.host
      ? referrer.hostname.replace(/^www\./, "")
      : null) ??
    (referrer ? "site" : "direct");
  params.set("src", source);
  params.set("from", here.pathname);
  for (const name of ["utm_medium", "utm_campaign"]) {
    const value = here.searchParams.get(name);
    if (value) params.set(name, value);
  }
  for (const a of document.querySelectorAll<HTMLAnchorElement>("a[href]")) {
    const url = new URL(a.href, here);
    if (url.origin !== here.origin) continue;
    if (
      url.pathname !== INTERNAL_PREFIX &&
      url.pathname !== `${INTERNAL_PREFIX}/`
    )
      continue;
    for (const [name, value] of params) url.searchParams.set(name, value);
    a.href = url.pathname + url.search + url.hash;
  }
};
