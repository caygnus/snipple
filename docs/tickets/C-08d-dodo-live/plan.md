# C-08d: Dodo live Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Dodo live (split from C-08: Store submissions and Dodo live)

**Spec:** [spec.md](spec.md); lane rules in [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md) ("Global Constraints" apply to this ticket).

---

### C-08d: Dodo live

Split from C-08 · Depends on: C-03 (Path 4 done on test keys; C-04a's webhook URL and deploy job before it) · Blocks: nothing · Size: 0.75 h · Owner: Lane 7 owner

- [ ] **Dodo live** (Lane 7 owner, following Lane 7's go-live steps): when the Dodo account is approved: live product, live webhook endpoint `https://<domain>/v1/payments/webhook` with the events Lane 7 handles, live keys, `DODO_PRODUCT_ID`, `DODO_PAYMENTS_ENVIRONMENT=live_mode` and `BILLING_UPGRADE_ENABLED=true` in Infisical `prod`, redeploy (decision 52: flip the flag, then test); right after, one real upgrade and refund by the owner; if that fails, set `BILLING_UPGRADE_ENABLED=false` and redeploy until fixed. Until the account is approved, hosted runs with `BILLING=on` and `BILLING_UPGRADE_ENABLED=false`: limits apply and the upgrade button says "Paid plan coming soon" (D34).

**Done when:** Dodo is either live-and-tested or hosted runs with `BILLING_UPGRADE_ENABLED=false` (D34).
