# pkg/sources

The platform-neutral data layer: the `SavedPost` format (`snipple.post.v1`), one URL adapter per platform and a registry that picks the first adapter whose `Match` is true, with `web` last. It imports no Snipple code and no other block.

- `sources.SavedPost` is the single owner of the field list; A-03 generates the OpenAPI schema from it.
- `Registry.Parse(raw)` refuses non-http(s), no host, over 2048 characters, IP-literal hosts and `localhost`, and returns a `Ref` (canonical URL, platform, external id).
- `sources.Normalize` fills `Platform` from the URL and keeps an unknown valid slug with `web` rules.
- `builtin.New(sources.Config{})` / `builtin.Module()` build the registry with the seven adapters. They live in `builtin`, not `sources`, because the adapters import `sources` and Go forbids the cycle.
- Optional capabilities (`ExportParser`, `MetadataSource`, `FetchPolicy`, `FetchMapper`) are declared here. The instagram, tiktok, youtube and linkedin adapters implement `ExportParser` in their `export.go`; they read a platform's official data export from an `fs.FS` and never ask for a login.
- `sources.ParsePostFile` streams a `snipple.post.v1` file (a JSON array or NDJSON), refusing unknown fields outside `extra` and numeric ids; `LooksLikePostFile` sniffs the first 4 KB. `testdata/postfile/full.json` holds every field.
- `ReadFiles`, `MatchBase`, `ReadCSV`, `ParseTime` and `UnixTime` are the helpers the parsers share.
