import { createApiClient } from "@snipple/api-client";

import { getAccessToken } from "./auth";
import type { ServerSettings } from "./server";

export const backgroundApi = (s: ServerSettings) =>
  createApiClient(s.baseUrl, getAccessToken);
