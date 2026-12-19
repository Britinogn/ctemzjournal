create table public.forecast_journal (
  id uuid primary key default gen_random_uuid(),
  user_id uuid not null references public.profiles (id) on delete cascade,
  pair text not null,
  direction text not null check (direction in ('bullish', 'bearish', 'uncertain')),
  timeframe text not null check (timeframe in ('M15', 'H1', 'H4', 'D1', 'W1')),
  reasoning text not null,
  confirmation text not null default '',
  invalidation text not null default '',
  expires_at timestamptz not null,
  outcome text check (outcome in ('matched', 'invalidated', 'mixed')),
  review_notes text not null default '',
  reviewed_at timestamptz,
  created_at timestamptz not null default now(),
  updated_at timestamptz not null default now(),
  check ((outcome is null) = (reviewed_at is null))
);

create index forecast_journal_user_created_idx
  on public.forecast_journal (user_id, created_at desc, id desc);

alter table public.forecast_journal enable row level security;
create policy forecast_journal_owner_all on public.forecast_journal
  for all to authenticated using (auth.uid() = user_id)
  with check (auth.uid() = user_id);
create trigger trg_forecast_journal_updated before update on public.forecast_journal
  for each row execute function public.set_updated_at();
