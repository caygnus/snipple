-- +goose Up
-- Row-level security makes Postgres check the owner before a text match, so no query the server runs can use this index.
drop index app.items_search_idx;

-- +goose Down
create index items_search_idx on app.items using gin (search_tsv) where record_status = 'active';
