# Site perf

Measures how `apps/site` behaves after it loads: scroll smoothness, idle cost
and pointer cost. Lighthouse already scores 100 on load, so this covers what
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
