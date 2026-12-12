---
id: L4A-08
title: "Ask"
lane: lane-4c-android-features
size_h: 0.75
waits_for: [L4A-07, L4A-06b]
blocks: [L4A-16, L4C-03]
features: [F11, F10]
---

# L4A-08: Ask

## Why

Sometimes a person wants an answer, not a list: "Which Goa cafés did I save that are open late?". Ask answers from their own saves with numbered links, as a mode of Find rather than a second search or screen (D47, `docs/brand/journeys.md` J6).

## What it must do

- When Find's query is a question, Find offers "Ask your saves" above the search results. Tapping it calls `AskViewModel.ask(findState.query, findState.filters)`; the answer shows at the top of Find's results list, above the cited saves (Find's "Ask answer" state). No separate screen, route or tab.
- `AskOffer.isQuestion(q)` is true when the trimmed query is 1 to 500 characters and ends with `?` or its first word, lower-cased, is one of `which`, `what`, `where`, `when`, `who`, `how`, `why`, `can`, `did`, `do`, `does`, `is`, `are`. Over 500 characters: no offer.
- The answer is plain text; `[n]` markers stay as the model typed them.
- Citations show as numbered `ItemCardView`s built from `citations[].item`, in order; tapping opens `ItemRoute(item.id)`, never anything from the answer text.
- `fell_back` → "Couldn't write an answer; these saves match best" over `fallback_results`.
- `over_quota` → "You've used this month's questions" + Upgrade when `billing_enabled`; Upgrade navigates to `HomeRoute(tab = HomeTab.YOU)` (Plan, L4A-13b, which handles `upgrade_enabled = false`).
- 501 → "Ask isn't available on this server". 429 or any other failure → "Couldn't write an answer. Try again in a minute."
- A blank question is not sent.
- Find's filters go in `filters` as `AskFilters` (`platforms`, `author`, `collection_id`, `from`, `to`; no statuses); no filters set → `filters` omitted.

## Gives

- `AskApi` (`AskRequest`, `AskFilters`, `AskResponse`, `Citation`), `AskViewModel(ask, config)` (`state`, `ask`, `clear`), `AskState`, `AskOffer.isQuestion`, and `AskAnswer` (`ask/ui/AskAnswer.kt`, a block inside `FindScreen`, not a screen).
- `ContractJsonTest.roundTrips_ask_response`.

## Uses

- `FindScreen` and `FindState` (`query`, `filters`) from L4A-06b; `ItemCardView`, `Filters` and `ItemRoute` from L4A-06a; `HomeRoute`/`HomeTab` from L4A-06b.
- `ask_response.json` from L4A-02; `ServerConfig.billing_enabled` from L4A-03.

## Out of scope

- The server's answer and citations: L6-04. Search itself: L4A-06b. The `ask_sent` analytics call: L4A-14.

## Done when

`./gradlew testDebugUnitTest --tests '*AskViewModel*' --tests '*AskOffer*' --tests '*ContractJsonTest*'` passes.

## Read first

- Lane overview: [docs/plans/lane-4a-android.md](../../plans/lane-4a-android.md)
- Plan: [plan.md](plan.md)
- Lane 4c overview: [docs/plans/lane-4c-android-features.md](../../plans/lane-4c-android-features.md); Lane 4a "Global Constraints" (untrusted content).
- `docs/architecture.md`: "Search", "AI failure handling".
- `docs/plans/README.md`: D47.
- `docs/brand/journeys.md` (J6), `docs/brand/colour.md`, `docs/brand/type.md`.
