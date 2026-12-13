-- name: Ping :one
select 1;

-- name: ReembedSources :many
select id, title, summary, summary_original, tags, note, caption, ocr_text, transcript, page_text
from app.items
where user_id = @user_id
  and record_status = 'active'
  and id > @after_id
  and (cardinality(@ids::text[]) = 0 and understood_depth is not null or id = any(@ids::text[]))
order by id
limit @batch;

-- name: UpsertEmbedding :exec
insert into app.item_embeddings (item_id, user_id, model, embedding)
select i.id, i.user_id, @model, @embedding
from app.items i
where i.id = @item_id and i.user_id = @user_id and i.record_status = 'active'
on conflict (item_id) do update set model = excluded.model, embedding = excluded.embedding;
