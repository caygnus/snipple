-- name: Ping :one
select 1;

-- name: RelatedTarget :one
select e.embedding, i.saved_at
from app.item_embeddings e
join app.items i on i.id = e.item_id
where e.item_id = @item_id and i.record_status = 'active';
