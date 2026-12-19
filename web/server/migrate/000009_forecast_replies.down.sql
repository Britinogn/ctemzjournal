drop index if exists public.forecast_comments_parent_idx;
alter table public.forecast_comments drop column if exists parent_id;
