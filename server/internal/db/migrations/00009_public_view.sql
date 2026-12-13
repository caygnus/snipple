-- +goose Up
-- Runs as its owner (the migration role, a table owner without FORCE RLS), which is how it
-- reads across users. Left joins keep a published empty collection as one row.
create view app.public_collection_items with (security_invoker = false) as
select c.public_slug as slug, c.name as collection_name, i.title, i.summary, i.note, i.url, ci.added_at
from app.collections c
left join app.collection_items ci on ci.collection_id = c.id and ci.record_status = 'active'
left join app.items i on i.id = ci.item_id and i.record_status = 'active'
where c.public_slug is not null and c.record_status = 'active';

grant select on app.public_collection_items to app_rw;

-- +goose Down
drop view if exists app.public_collection_items;
