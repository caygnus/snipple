-- name: Ping :one
select 1;

-- name: PublicItems :many
select collection_name, title, summary, note, url
from app.public_collection_items
where slug = @slug
order by added_at desc nulls last
limit 500;
