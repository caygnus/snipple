-- name: Ping :one
select 1;

-- name: SpentOn :one
select usd_micros from app.ai_spend where day = @day;

-- name: AddSpend :exec
insert into app.ai_spend (day, usd_micros) values (@day, @micros)
on conflict (day) do update set usd_micros = ai_spend.usd_micros + excluded.usd_micros;
