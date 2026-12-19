alter table public.forecast_comments
  add column parent_id uuid references public.forecast_comments(id) on delete set null;
create index forecast_comments_parent_idx on public.forecast_comments(parent_id);
