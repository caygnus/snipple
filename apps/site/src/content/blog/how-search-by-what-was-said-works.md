---
title: How search by what was said works
description:
  How a search box can match a line you half remember from a saved video, in
  plain words, for anyone who saves reels and videos.
date: 2026-12-14
updated: 2026-12-14
cluster: find
intent: learn
infoGain:
  A plain walk through four ways to match a half-remembered line (exact words,
  meaning, both, and a second look at the best matches), the same four our
  public benchmark compares.
---

You type what you remember, and search compares your words with what was said in
each saved video. It can match the exact words, match the meaning, do both, or
do both and then take a second look at the best few. Each way finds saves the
others miss, and we are still measuring which one finds the right save most
often.

## First, there has to be something to search

A saved list in Instagram, TikTok or YouTube is a list of links. The words
someone said in a video are in the video, not in that list. That is
[why an app's own search can't find what was said](/blog/why-in-app-search-cant-find-what-was-said).

So the first step is getting the words out: listening to the video and keeping
what was said, with the moment each line was said. Everything below searches
that text.

## The four ways to match

Say you saved a cooking reel months ago. You remember two things: the cook said
something about burning the garlic on purpose, and they mentioned a pasta place
near a station. Here is how each method handles that.

### 1. Exact words (keyword search)

Keyword search looks for the words you typed in what was said. It shines when
you remember an odd word or phrase that few other videos use: a dish name, a
brand, a street, "burn the garlic on purpose".

Where it fails: you remember the idea, not the words. Type "that pasta place
near the station" when the cook actually said "a tiny trattoria two minutes from
the metro", and not one word matches.

### 2. Meaning (embedding search)

Embedding search turns your words, and each part of what was said, into a set of
numbers that stands for the meaning. Then it finds the parts closest to yours.
"Pasta place near the station" lands close to "trattoria two minutes from the
metro", because they mean nearly the same thing.

Where it fails: you remember one exact, unusual word. Meaning-matching sees
"garlic, cooking" and may put ten other garlic videos above the one that used
the phrase you remember.

### 3. Both at once (hybrid)

A hybrid runs both searches and merges the two result lists. A save that does
well on either one can rise to the top. This helps when you remember one exact
word and a vague idea at the same time.

### 4. Both, then a second look (re-ranked)

The fourth method takes the hybrid's best matches and has Claude read them
against what you typed, then puts them in a new order. Think of a friend looking
over a shortlist. It adds a step to every search, so it has to earn its place by
finding the right save more often.

## What you see in the results

Whichever method runs, a result shows the line that matched and when it was said
in the video. You can tell at a glance whether it is the one you meant, without
rewatching the whole thing.

## Which one wins

That is the question our benchmark asks. It saves real public posts, has someone
write what they remember at least two days later, and checks which method brings
back the right post. The method is in
[how we test search for half-remembered saves](/blog/how-we-test-search-for-half-remembered-saves).
We have not published results yet, so we won't claim here that one method beats
another.

## Using this in any search box

You can use the same idea today, in an app's search or in a data export file you
open in a text editor:

- **A box that matches words wants the odd word.** Type the name, the dish, the
  place or the creator's handle, not a summary in your own words.
- **Try the creator's words, not yours.** If you remember a phrase, type it the
  way they would have said it.
- **Search a piece of the word.** In a text editor, "garl" finds "garlic" and
  "garlicky".
- **If nothing matches, change what you remember.** Try when you saved it or who
  posted it instead. The
  [guide to finding a reel you saved](/blog/find-a-reel-you-saved) covers those
  routes.

## Where Snipple fits

Snipple listens to a video when you share its link and keeps what was said.
Later you type what you remember, and it shows you the line and when it was
said. The [FAQ](/docs/faq) lists the apps it works with.

## What this is based on

We have not published benchmark results. This post comes from the benchmark's
README and protocol in our open-source repo, checked on 2026-12-14. The example
reel is made up to show how the methods differ.

- [Benchmark README](https://github.com/omkar273/snipple/blob/main/bench/README.md)
- [Benchmark protocol](https://github.com/omkar273/snipple/blob/main/bench/PROTOCOL.md)
