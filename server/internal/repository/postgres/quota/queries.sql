-- name: Ping :one
select 1;

-- name: GetPlan :one
select plan from app.users where id = @user_id;

-- name: ReserveMonthly :one
insert into app.usage (user_id, month, saves, audio_seconds, asks)
values (@user_id, @month,
  case when @kind::text = 'saves' then @n::bigint else 0 end,
  case when @kind::text = 'audio_seconds' then @n::bigint else 0 end,
  case when @kind::text = 'asks' then @n::bigint else 0 end)
on conflict (user_id, month) do update set
  saves = usage.saves + excluded.saves,
  audio_seconds = usage.audio_seconds + excluded.audio_seconds,
  asks = usage.asks + excluded.asks
where @lim::bigint < 0 or
  (case @kind::text when 'saves' then usage.saves when 'audio_seconds' then usage.audio_seconds else usage.asks end) + @n::bigint <= @lim::bigint
returning 1;

-- name: ReserveDaily :one
insert into app.usage_daily (user_id, day, saves, audio_seconds, asks)
values (@user_id, @day,
  case when @kind::text = 'saves' then @n::bigint else 0 end,
  case when @kind::text = 'audio_seconds' then @n::bigint else 0 end,
  case when @kind::text = 'asks' then @n::bigint else 0 end)
on conflict (user_id, day) do update set
  saves = usage_daily.saves + excluded.saves,
  audio_seconds = usage_daily.audio_seconds + excluded.audio_seconds,
  asks = usage_daily.asks + excluded.asks
where @lim::bigint < 0 or
  (case @kind::text when 'saves' then usage_daily.saves when 'audio_seconds' then usage_daily.audio_seconds else usage_daily.asks end) + @n::bigint <= @lim::bigint
returning 1;

-- name: RecordMonthly :exec
insert into app.usage (user_id, month, saves, audio_seconds, asks, ai_tokens)
values (@user_id, @month,
  case when @kind::text = 'saves' then @n::bigint else 0 end,
  case when @kind::text = 'audio_seconds' then @n::bigint else 0 end,
  case when @kind::text = 'asks' then @n::bigint else 0 end,
  case when @kind::text = 'ai_tokens' then @n::bigint else 0 end)
on conflict (user_id, month) do update set
  saves = usage.saves + excluded.saves,
  audio_seconds = usage.audio_seconds + excluded.audio_seconds,
  asks = usage.asks + excluded.asks,
  ai_tokens = usage.ai_tokens + excluded.ai_tokens;

-- name: RecordDaily :exec
insert into app.usage_daily (user_id, day, saves, audio_seconds, asks, ai_tokens)
values (@user_id, @day,
  case when @kind::text = 'saves' then @n::bigint else 0 end,
  case when @kind::text = 'audio_seconds' then @n::bigint else 0 end,
  case when @kind::text = 'asks' then @n::bigint else 0 end,
  case when @kind::text = 'ai_tokens' then @n::bigint else 0 end)
on conflict (user_id, day) do update set
  saves = usage_daily.saves + excluded.saves,
  audio_seconds = usage_daily.audio_seconds + excluded.audio_seconds,
  asks = usage_daily.asks + excluded.asks,
  ai_tokens = usage_daily.ai_tokens + excluded.ai_tokens;
