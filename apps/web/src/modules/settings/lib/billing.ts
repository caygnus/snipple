import type { Me } from "#lib/me.ts";
import type { ServerConfig } from "#lib/runtime.ts";

export interface BillingView {
  plan: "Free" | "Snipple Plus";
  action: "upgrade" | "coming_soon" | "manage";
}

export const billingView = (
  me: Me,
  config: ServerConfig,
): BillingView | null => {
  if (!config.billing_enabled) return null;
  if (me.plan === "paid") return { plan: "Snipple Plus", action: "manage" };
  return {
    plan: "Free",
    action: config.upgrade_enabled ? "upgrade" : "coming_soon",
  };
};
