-- +goose Up
alter table app.items
  add column saves_charged_at timestamptz,
  add column audio_charged_at timestamptz,
  add column understood_depth text check (understood_depth in ('text', 'full'));

-- +goose Down
alter table app.items
  drop column saves_charged_at,
  drop column audio_charged_at,
  drop column understood_depth;
