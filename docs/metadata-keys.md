# Metadata keys

Every table in schema `app` has `metadata jsonb`. Core logic never filters, joins or sorts on a key; a key that becomes queried is promoted to a column.

| key | table | meaning | written by |
|---|---|---|---|
