-- name: Ping :one
select 1;

-- name: RelatedTarget :one
select e.embedding, i.saved_at
from app.item_embeddings e
join app.items i on i.id = e.item_id and i.user_id = e.user_id
where e.item_id = @item_id and e.user_id = @user_id and i.record_status = 'active';
