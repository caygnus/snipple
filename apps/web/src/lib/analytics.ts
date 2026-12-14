import posthog, { type CaptureResult } from "posthog-js";
import { meQuery } from "./me";
import { queryClient } from "./query-client";
import type { Runtime, ServerConfig } from "./runtime";

export const TAP_TARGETS = [
  "search_submit",
  "filter_change",
  "open_original",
  "note_save",
  "import_upload",
  "telegram_link",
  "export_download",
  "upgrade",
  "manage_subscription",
  "delete_account",
  "consent_allow",
  "consent_deny",
] as const;

export const KEPT_PROPS: readonly string[] = [
  "token",
  "distinct_id",
  "$device_id",
  "$session_id",
  "$window_id",
  "$insert_id",
  "$time",
  "$lib",
  "$lib_version",
  "$is_identified",
  "$process_person_profile",
  "$anon_distinct_id",
  "$os",
  "$os_version",
  "$browser",
  "$browser_version",
  "$device_type",
  "$screen_height",
  "$screen_width",
  "$viewport_height",
  "$viewport_width",
  "$browser_language",
  "$timezone",
  "$current_url",
  "$pathname",
  "$host",
  "$referrer",
  "$referring_domain",
  "route",
  "target",
  "$exception_list",
  "$exception_level",
];

let started = false;
let sharing = true;
let currentRoute = "/unknown";

type Dict = Record<string, unknown>;

const isDict = (v: unknown): v is Dict => typeof v === "object" && v !== null;

const scrubUrl = (url: unknown, page: string): unknown => {
  if (typeof url === "string" && url.includes("/_app/"))
    return url.split(/[?#]/)[0] ?? page;
  return typeof url === "string" ? page : url;
};

const scrubFrame = (frame: unknown, page: string): unknown =>
  isDict(frame)
    ? {
        ...frame,
        filename: scrubUrl(frame["filename"], page),
        abs_path: scrubUrl(frame["abs_path"], page),
      }
    : frame;

const scrubException = (entry: unknown, page: string): unknown => {
  if (!isDict(entry) || !isDict(entry["stacktrace"])) return entry;
  const frames = entry["stacktrace"]["frames"];
  if (!Array.isArray(frames)) return entry;
  return {
    ...entry,
    stacktrace: {
      ...entry["stacktrace"],
      frames: frames.map((frame: unknown) => scrubFrame(frame, page)),
    },
  };
};

export const scrubEvent = (e: CaptureResult | null): CaptureResult | null => {
  if (!e || !sharing) return null;
  const exceptions: unknown = e.properties["$exception_list"];
  const first: unknown = Array.isArray(exceptions) ? exceptions[0] : undefined;
  if (e.event === "$exception" && isDict(first) && first["type"] === "ApiError")
    return null;

  const route = String(e.properties["route"] ?? currentRoute);
  const page = location.origin + route;
  const props: Dict = {};
  for (const key of KEPT_PROPS) {
    if (key in e.properties) props[key] = e.properties[key];
  }
  if (Array.isArray(exceptions))
    props["$exception_list"] = exceptions.map((x: unknown) =>
      scrubException(x, page),
    );
  props["$current_url"] = page;
  props["$pathname"] = route;
  props["$host"] = location.host;
  props["$referrer"] = "$direct";
  props["$referring_domain"] = "$direct";
  return { ...e, properties: props, $set: undefined, $set_once: undefined };
};

export const initAnalytics = (
  config: ServerConfig,
  signedIn: boolean,
): void => {
  if (!config.posthog_key) return;
  started = true;
  sharing = !signedIn;
  posthog.init(config.posthog_key, {
    api_host: config.posthog_host,
    persistence: "memory",
    autocapture: false,
    capture_pageview: false,
    capture_pageleave: false,
    disable_session_recording: true,
    capture_exceptions: true,
    person_profiles: "identified_only",
    before_send: scrubEvent,
  });
};

export const setSharing = (on: boolean): void => {
  sharing = on;
  if (!started) return;
  if (on) posthog.opt_in_capturing({ captureEventName: false });
  else posthog.opt_out_capturing();
};

export const identify = (userId: string): void => {
  if (started) posthog.identify(userId);
};

export const syncSharing = async (rt: Runtime): Promise<void> => {
  if (!started) return;
  try {
    const me = await queryClient.query(meQuery(rt));
    setSharing(me.share_usage_data);
    if (me.share_usage_data) identify(me.id);
  } catch {
    setSharing(false);
  }
};

export const pageview = (routeId: string | null): void => {
  currentRoute = routeId?.replaceAll(/\/\([^/]*\)/g, "") ?? "/unknown";
  if (started) posthog.capture("$pageview", { route: currentRoute });
};

export const tap = (target: (typeof TAP_TARGETS)[number]): void => {
  if (started) posthog.capture("ui_tap", { target });
};

export const resetAnalytics = (): void => {
  if (started) posthog.reset();
};
