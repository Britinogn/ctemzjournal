create table public.weekly_reviews (
  user_id uuid not null references public.profiles (id) on delete cascade,
  week_start date not null,
  wins text not null default '',
  improvements text not null default '',
  focus text not null default '',
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  primary key (user_id, week_start)
);

alter table public.weekly_reviews enable row level security;
create policy weekly_reviews_owner_all on public.weekly_reviews
  for all to authenticated using (auth.uid() = user_id)
  with check (auth.uid() = user_id);
create trigger trg_weekly_reviews_updated before update on public.weekly_reviews
  for each row execute function public.set_updated_at();
