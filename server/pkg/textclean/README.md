# pkg/textclean

`textclean.Clean(s)` removes NUL bytes and invalid UTF-8, which Postgres refuses in a text parameter. Stdlib only, no `fx.Module` (a pure function has nothing to provide).

Search and Ask run user input through it before it reaches Postgres or the AI. `pkg/hybridsearch` cannot import it (a block imports no other `pkg/*`), so its `Terms` repeats the same two stdlib calls.
