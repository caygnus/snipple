import { createApiClient } from "@snipple/api-client";
import { send } from "./messages";
import type { ServerSettings } from "./server";

export const popupApi = (s: ServerSettings) =>
  createApiClient(s.baseUrl, async () =>
    send<string | null>({ type: "get-token" }),
  );
