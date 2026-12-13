-- name: EnsureUser :one
insert into app.users (id, email) values ($1, $2)
on conflict (id) do update set id = excluded.id
returning id, email;
