# pkg/media

The shared media volume: audio, frames and thumbnails keyed by path. It imports no Snipple code and no other block.

- `media.New(dir)`; `Put(ctx, key, r, maxBytes)` writes atomically (temp file, then rename), refuses keys with `..` or a leading `/`, and fails with `ErrTooLarge` past `maxBytes`.
- `Open`, `Path` (for ffmpeg and the fetcher), `Delete(prefix)` and `Sweep(olderThan, prefix)`.
- `media.Module()` provides `*Store` from a `media.Config{Dir}` the host supplies.
