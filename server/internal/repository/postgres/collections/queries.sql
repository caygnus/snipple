-- name: Ping :one
select 1;

-- name: ListCollections :many
select c.id, c.name, c.origin, c.public_slug, c.created_at,
  (select count(*) from app.collection_items ci join app.items i on i.id = ci.item_id
    where ci.collection_id = c.id and ci.record_status = 'active' and i.record_status = 'active')::int as item_count,
  array_remove(array[
    case when exists (select 1 from app.collection_items ci join app.items i on i.id = ci.item_id
                      where ci.collection_id = c.id and ci.record_status = 'active' and i.record_status = 'active'
                        and jsonb_typeof(i.structured->'recipe'->'ingredients') = 'array'
                        and i.structured->'recipe'->'ingredients' <> '[]'::jsonb) then 'shopping_list' end,
    case when exists (select 1 from app.collection_items ci join app.items i on i.id = ci.item_id
                      where ci.collection_id = c.id and ci.record_status = 'active' and i.record_status = 'active'
                        and jsonb_typeof(i.structured->'places') = 'array'
                        and i.structured->'places' <> '[]'::jsonb) then 'map' end
  ], null)::text[] as outcomes
from app.collections c
where c.record_status = 'active'
order by c.created_at desc, c.id desc;

-- name: InsertCollection :one
insert into app.collections (id, user_id, name) values (@id, app.current_user_id(), @name)
returning id, name, origin, public_slug, created_at, 0::int as item_count, '{}'::text[] as outcomes;

-- name: UpdateCollection :one
update app.collections c set
  name = coalesce(sqlc.narg(name), c.name),
  public_slug = case when @unpublish::boolean then null else coalesce(c.public_slug, sqlc.narg(slug)) end,
  published_at = case when @unpublish::boolean then null when sqlc.narg(slug) is null then c.published_at else coalesce(c.published_at, now()) end
where c.id = @id and c.record_status = 'active'
returning c.id, c.name, c.origin, c.public_slug, c.created_at,
  (select count(*) from app.collection_items ci join app.items i on i.id = ci.item_id
    where ci.collection_id = c.id and ci.record_status = 'active' and i.record_status = 'active')::int as item_count,
  array_remove(array[
    case when exists (select 1 from app.collection_items ci join app.items i on i.id = ci.item_id
                      where ci.collection_id = c.id and ci.record_status = 'active' and i.record_status = 'active'
                        and jsonb_typeof(i.structured->'recipe'->'ingredients') = 'array'
                        and i.structured->'recipe'->'ingredients' <> '[]'::jsonb) then 'shopping_list' end,
    case when exists (select 1 from app.collection_items ci join app.items i on i.id = ci.item_id
                      where ci.collection_id = c.id and ci.record_status = 'active' and i.record_status = 'active'
                        and jsonb_typeof(i.structured->'places') = 'array'
                        and i.structured->'places' <> '[]'::jsonb) then 'map' end
  ], null)::text[] as outcomes;

-- name: ArchiveCollection :execrows
update app.collections set record_status = 'archived' where id = @id and record_status = 'active';

-- name: CollectionActive :one
select exists (select 1 from app.collections where id = @id and record_status = 'active')::boolean;

-- name: AddCollectionItems :exec
insert into app.collection_items (collection_id, item_id, user_id)
select @collection_id, i.id, app.current_user_id()
from app.items i
where i.id = any(@item_ids::text[]) and i.record_status = 'active'
on conflict (collection_id, item_id) do update set record_status = 'active', added_by = 'user';

-- name: ArchiveCollectionItem :execrows
update app.collection_items ci set record_status = 'archived'
where ci.collection_id = @collection_id and ci.item_id = @item_id and ci.record_status = 'active'
  and exists (select 1 from app.collections c where c.id = ci.collection_id and c.record_status = 'active');

-- name: OutcomeRows :many
select i.id, coalesce(i.structured->'recipe'->'ingredients', '[]'::jsonb)::text as ingredients,
  coalesce(i.structured->'places', '[]'::jsonb)::text as places
from app.collection_items ci
join app.items i on i.id = ci.item_id
where ci.collection_id = @id and ci.record_status = 'active' and i.record_status = 'active'
order by i.saved_at, i.id;
