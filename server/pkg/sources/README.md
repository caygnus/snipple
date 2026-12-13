# pkg/sources

The platform-neutral data layer: the `SavedPost` format (`snipple.post.v1`), one URL adapter per platform and a registry that picks the first adapter whose `Match` is true, with `web` last. It imports no Snipple code and no other block.

- `sources.SavedPost` is the single owner of the field list; A-03 generates the OpenAPI schema from it.
- `Registry.Parse(raw)` refuses non-http(s), no host, over 2048 characters, IP-literal hosts and `localhost`, and returns a `Ref` (canonical URL, platform, external id).
- `sources.Normalize` fills `Platform` from the URL and keeps an unknown valid slug with `web` rules.
- `builtin.New(sources.Config{})` / `builtin.Module()` build the registry with the seven adapters. They live in `builtin`, not `sources`, because the adapters import `sources` and Go forbids the cycle.
- Optional capabilities (`ExportParser`, `MetadataSource`, `FetchPolicy`, `FetchMapper`) are declared here and implemented by later tickets.
