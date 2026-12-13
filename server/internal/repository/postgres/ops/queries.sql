-- name: Ping :one
select 1;

-- name: SpendToday :one
select coalesce((select usd_micros from app.ai_spend where day = (now() at time zone 'utc')::date), 0)::bigint;
