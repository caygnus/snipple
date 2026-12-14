---
title: How we test search for half-remembered saves
description:
  Our public test for finding saves from memory, with real public posts, queries
  written two days later and one right answer each. Method now, results later.
date: 2026-12-14
updated: 2026-12-14
cluster: find
intent: research
infoGain:
  The full test method (queries written from memory at least two days after
  saving, one right answer each, no tuning on the test queries), published
  before any results.
---

We test search the way you use it: save real public posts, wait at least two
days, write what we remember without looking, and check whether search brings
back the right post. We have not published results yet. This post is the method,
put out first so the results can be checked against it.

## The rules

These four rules come straight from the benchmark's protocol:

1. **Public posts only.** Nothing private goes into the test set.
2. **Queries come from memory.** Each one is written at least two days after
   saving the post, without looking at it.
3. **One expected post per query.**
4. **No tuning.** No search setting is tuned on these queries.

Here is why each one matters to us:

- **Two days** keeps the queries honest. Written right after saving, a query
  tends to copy the caption. Two days later you remember the way people really
  do: the idea, a scrap of a line, roughly what it was about.
- **One expected post** makes scoring plain. The right post either comes back or
  it doesn't.
- **No tuning** means the score measures search, not how well we fitted search
  to our own test.
- **Public posts only** means the test set can be shared.

## What we compare

The benchmark runs the same queries against the same posts with four methods:

- keyword search, which matches the words you typed
- embedding search, which matches meaning
- a hybrid of the two
- the hybrid, re-ranked by Claude

[How search by what was said works](/blog/how-search-by-what-was-said-works)
explains each one with examples, and where each one fails.

## What else it measures

Search can't find a post by what was said if it could never read the post. So
the benchmark also measures how often Instagram, LinkedIn, X and YouTube let
anyone reach a post's text at all. Posts that are deleted, private or behind a
login are part of the picture, not noise.
[Why a saved post stops opening](/blog/why-a-saved-post-stops-opening) covers
that side.

## What a test set looks like

A test set is two files. `posts.csv` lists each post as `id,url,platform`.
`queries.jsonl` holds one query per line, naming the post it should find:

```json
{ "query": "...", "expected": "p001" }
```

The repo ships links and queries, never anyone's posts.

## Why a re-run won't match exactly

The protocol is open about what moves between runs:

- **Summaries change a little.** The summaries Claude writes are not identical
  from run to run, so keyword, embedding and re-rank scores move a little.
- **Posts disappear.** Posts get deleted or made private, so the share of
  readable posts drifts over time.
- **Each run is labelled.** The results header records the date, the models and
  the library versions.
- **Failures are retried.** A re-run retries posts that failed extraction or
  whose summary fell back, and keeps the rest.
- **No silent fallback.** If any re-rank call fell back to the plain hybrid
  order (Claude refused, errored or had no credentials), the run refuses to
  write results. It can be forced to publish anyway, and then the results carry
  a warning at the top.

## Run it on your own saves

The benchmark is open source. Its README walks through it: try the small seed
set first (a smoke test, not part of the results), then save public posts
through the prototype bot, export them, delete any rows that aren't public,
write your queries from memory two days later, and run it.

You can also run a rough version on any app with no code at all:

1. Save ten public posts you care about.
2. Two days later, write one line per post from memory, without looking.
3. Type each line into the app's search and count how many times the right post
   comes back first.

That count is a fair picture of how that search treats your memory. For the
misses, the [guide to finding a reel you saved](/blog/find-a-reel-you-saved)
covers other routes, like browsing by date or searching your data export.

## What would change our mind

- **Re-ranking has to win to stay.** Our architecture notes say the default
  search is whichever method wins the benchmark, and re-ranking is not the
  default unless it wins. If it doesn't beat the plain hybrid, it doesn't earn
  the extra step.
- **If keyword search does as well as the rest,** the extra methods aren't worth
  their cost, and we should say so.

## Limits we already know

- Our results will come from our own saves and our own memory. Yours may differ,
  which is why the code is there for you to run.
- With one expected post per query, a query that fits two posts counts only one
  of them as right.

## Where Snipple fits

Snipple listens to a video when you share its link and keeps what was said. You
type what you remember, and it shows you the line and when it was said. This
benchmark is how we decide which way of matching does that best. The
[FAQ](/docs/faq) answers the common questions.

## What this is based on

No results have been published yet. This post comes from the benchmark's
protocol and README, and the search section of our architecture notes, all in
our open-source repo, checked on 2026-12-14.

- [Benchmark protocol](https://github.com/omkar273/snipple/blob/main/bench/PROTOCOL.md)
- [Benchmark README](https://github.com/omkar273/snipple/blob/main/bench/README.md)
- [Architecture notes](https://github.com/omkar273/snipple/blob/main/docs/architecture.md)
