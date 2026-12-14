# Site perf

Two tools. `site:perf` measures how `apps/site` behaves after it loads: scroll
smoothness, idle cost and pointer cost. `site:compare` shows, effect by effect,
whether a change made the site look or move differently (see
[Compare effects](#compare-effects)).

`site:perf` measures how `apps/site` behaves after it loads: scroll smoothness,
idle cost and pointer cost. Lighthouse already scores 100 on load, so this covers what
Lighthouse does not. It is not part of `bun run ci`.

## Use it

```sh
bun run site:perf           # table
bun run site:perf --json    # { build, rows } on stdout, for budgets
```

- Builds `apps/site`, serves it with `astro preview` on a free port, drives
  Chrome with `playwright-core` and CDP, then stops the server. Takes about 2
  minutes.
- Chrome comes from `CHROME_PATH`, else the macOS default
  (`/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`).
- Run it on an otherwise quiet machine and compare runs from the same machine
  only; timings vary between runs (the 4x rows most), so repeat before trusting a small change.

## What runs

| Rows | What |
|---|---|
| `scroll desktop 1x / 4x` | wheel scroll through the whole page, 1440x900 at 2x |
| `scroll mobile 1x / 4x` | touch scroll through the whole page, 390x844 at 3x |
| `idle desktop at 0/33/67/100%` | nothing happens for 3 s at four scroll positions |
| `pointermove hero x240` | 240 mouse moves over the hero, 8 ms apart |

`4x` is CDP CPU throttling at 4x, a rough stand-in for a phone.

## What the numbers mean

- **fps**: `requestAnimationFrame` frames per second during the scroll.
- **frames >33ms**: frames that took longer than two 60 Hz frames, the ones a
  person sees as a stutter.
- **layouts/s**, **recalcs/s**: forced layouts and style recalculations per
  second. At idle these should be near 0; each is main-thread work whether or
  not a frame drops.
- **task ms/s**: main-thread task time per second. At idle this is the cost of
  doing nothing; lower is better, and on a slow CPU it is the headroom you have
  left.
- **pointer layouts**, **pointer task ms**: layouts and task time over the 240
  moves. Compare task ms with an idle window of the same length (about 2 s at
  idle), not with zero.
- **build**: JS and CSS bytes under `apps/site/dist`, raw and gzip, summed over
  every page.

## Caveats

- Headless Chrome on a fast Mac holds 60 fps even at 4x, so fps and frames
  over 33 ms understate jank on a real device. Trust layouts, recalcs and task
  time first.
- It cannot see GPU paint cost: backdrop blur, blend modes, filter blur and
  masked or 3D layers cost nothing here. Check those in a headed Chrome
  Performance trace on a real device.
- Localhost, so no network time. Only the homepage is scrolled.
- The idle window at 0% still includes the tail of the hero entrance.

## Compare effects

Rule for the perf PRs: no visible change. `site:compare` builds or takes two
versions of the site, serves both, and replays every effect in
[`effects.ts`](effects.ts) on each at the same animation time, scroll position
or pointer path. For each effect and config it writes a filmstrip (old row, new
row, pixel diff in red) and a report.

```sh
bun run site:compare                                   # origin/main vs this checkout
bun run site:compare --old origin/main --new .         # the same, spelled out
bun run site:compare --old ../snipple-main --new apps/site/dist
bun run site:compare --effects hero,how-pinned --configs desktop-light
bun run site:compare --list                            # effect ids
```

- `--old` and `--new` each take a built `dist` folder (has `index.html`), a
  checkout (has `apps/site`; it is built in place, so run `bun install` there
  first) or a git ref (built in a temporary worktree after `bun install`, which
  needs the network or a warm cache). Defaults: old `origin/main`, new `.`.
  `origin/main` is the local ref: `git fetch origin` first for the current one.
- `--effects` takes ids or id prefixes, comma separated; `--configs` takes
  substrings of `<viewport>-<theme>-<mode>` such as `mobile-dark` or
  `desktop-light-reduced`. A full run is every effect at desktop and mobile,
  light and dark, plus reduced-motion and motion-off for the effects that list
  those modes, and takes 20 minutes or more; filter to what a PR touches.
- `--out` (default `.scratch/site-compare`, git-ignored) gets
  `report.md`, `report.json` and `<effect>/<config>.png`. `--json` also prints
  the results.

How it holds things still: Chrome's animation playback rate is set to 0, so
every CSS animation sits at time 0 until the harness seeks it.

- `time` effects set every animation to each listed time and screenshot the
  target.
- `scroll`, `pointer` and `state` effects first jump finished animations to
  their end and freeze looping ones at 20 s, then screenshot, so they compare
  settled states. Scroll-driven (`view()`) animations are left alone and follow
  the scroll position.
- `scroll` puts `scrollY` at the anchor's top plus each offset and screenshots.
- `pointer` replays the same waypoints (fractions of the target box), waits
  1.5 s so easing settles, then screenshots and records the position and
  rotation of the `watch` elements.
- `state` hovers, clicks or presses keys in order and screenshots after each.

Reading the report:

| column | meaning |
|---|---|
| `maxDelta` | largest single channel change in any frame, 0 to 255 |
| `diffPx` | most pixels in one frame that changed by more than 32; over 30 is a `DIFF` unless the effect sets `tolerancePx` |
| `rectDevPx` | pointer effects: largest difference in left, top, width or height of a watched element, in px; over 1 is a `DIFF` |
| `rotDevDeg` | pointer effects: largest difference in rotation read from `transform`, in degrees; over 1 is a `DIFF` |
| `ERROR` | a selector is missing in one build, or the effect threw; the note says which |

A frame size that differs between old and new is a `DIFF`. Running old against
old gives zero `diffPx` and a `maxDelta` of 2 or less (anti-aliasing); check
that before trusting a diff.

Add or change an effect by editing the list in `effects.ts` (one entry: an id,
a `kind`, selectors, and the times, offsets, steps or waypoints). Entries can
narrow `viewports`, `themes` and `modes`, set `url` for another page, or set
`fresh` to reload the page first. Selectors must exist in both builds. A PR that
renames a class an effect uses updates that entry in the same PR.

Not covered:

- No-JS (`data-js` absent) and the tab auto-advance timer in Assistants, which
  depends on wall-clock time; `assistants-loop` reloads first and stays inside
  its first 6 s, and `assistants-tabs` covers click and keyboard selection.
- Waitlist submission (it would hit the network); `waitlist-states` covers the
  focus and empty-submit states only.
- Mid-flight frames of pointer easing (GSAP `quickTo` against a requestAnimationFrame
  loop differ by design); only the settled pose is compared. The Lenis wheel glide is also not
  compared, only where the scroll ends up.
- Desktop pointer effects run at 1440 px only; the phone profile has no fine pointer.
- GPU paint cost, as above: the pixels are compared, not how fast they were made.
