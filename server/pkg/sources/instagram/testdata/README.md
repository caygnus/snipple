Hand-made fixtures, written from the shapes in `docs/research/instagram-export.md` §1 and §4. No real export was available, and every handle, caption and URL here is invented. The new dialect has no raw sample in the research, so its nesting is reconstructed.

- `old/`: `saved_saved_media` posts and a flat `saved_saved_collections` list. `Travel` holds a post that is not in `saved_posts.json`; one handle is mojibake.
- `new/`: bare-array `label_values` files. The first caption is mojibake Hindi, the second URL carries a 28-character share suffix, the third has its URL in `href` only. The collections nest members under `Media`.
- `new_single/`: a collections file that is one bare object.
- `html/`, `unknown/`: files with no known dialect, read by the URL walker.
