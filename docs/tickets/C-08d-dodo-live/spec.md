---
id: C-08d
title: "Dodo live"
lane: phase-c-integrate-ship
size_h: 0.75
waits_for: [C-03]
blocks: []
features: []
split_from: C-08
---

# C-08d: Dodo live

## Why

Hosted users can pay for the paid plan once Dodo approves the account. Until then hosted runs free-only, with limits on and "Paid plan coming soon" on the upgrade button (D34). Owner: the Lane 7 owner.

## What it must do

- Follow Lane 7's go-live steps (lane runbook, "Part 2: Go-live for C-08d").
- Only when the Dodo account is approved: create the live product, the live webhook endpoint `https://<domain>/v1/payments/webhook` with the events Lane 7 handles, and live keys.
- Set `DODO_PRODUCT_ID`, `DODO_PAYMENTS_ENVIRONMENT=live_mode` and `BILLING_UPGRADE_ENABLED=true` in Infisical `prod`; redeploy (decision 52: flip the flag, then test).
- Right after, the owner makes one real upgrade and one refund.
- If that fails, set `BILLING_UPGRADE_ENABLED=false` and redeploy until it is fixed.
- Until the account is approved: hosted runs with `BILLING=on` and `BILLING_UPGRADE_ENABLED=false`; limits apply and the upgrade button says "Paid plan coming soon".

## Gives

- Hosted billing either live and tested, or free-only per D34.
- Live values for `DODO_PAYMENTS_*` and `DODO_PRODUCT_ID` in Infisical `prod`.

## Uses

- Webhook handler, checkout and portal from L7-04 and L7-05; the runbook from L7-09 and the Lane 7 overview.
- "Paid plan coming soon" on 409 `upgrade_unavailable` from Lane 4b's billing screen (L4B-09).
- The live hosted instance and deploy job from C-04a; "Change an env value and redeploy" from C-01's `deploy/README.md`.
- C-03 Path 4 finished on test keys, and C-03 Step 9 left `BILLING_UPGRADE_ENABLED=false`. The live switch replaces the test keys, so it waits for Path 4.

## Out of scope

- Test-mode checkout and cancel on the deployed instance: C-03 Path 4.
- Privacy policy naming Dodo: C-08a.
- Store submissions: C-08b, C-08c.

## Done when

Dodo is either live-and-tested or hosted runs with `BILLING_UPGRADE_ENABLED=false` (D34).

## Read first

- Lane overview: [docs/plans/phase-c-integrate-ship.md](../../plans/phase-c-integrate-ship.md)
- Plan: [plan.md](plan.md)
- [docs/plans/lane-7-billing.md](../../plans/lane-7-billing.md): Runbook, "Part 2: Go-live for C-08d"
- `docs/architecture.md`: Billing and quotas (hosted only)
- `docs/plans/README.md`: Decisions taken D34
