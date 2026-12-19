alter table public.forecast_journal
  add column title text not null default '',
  add column is_public boolean not null default false,
  add column moderation_status text not null default 'visible'
    check (moderation_status in ('visible', 'hidden', 'deleted')),
  add column published_at timestamptz;

create index forecast_community_feed_idx on public.forecast_journal (published_at desc, id desc)
  where is_public and moderation_status = 'visible';

create table public.forecast_images (
  id uuid primary key default gen_random_uuid(),
  forecast_id uuid not null references public.forecast_journal(id) on delete cascade,
  public_id text not null unique,
  created_at timestamptz not null default now()
);
create index forecast_images_forecast_idx on public.forecast_images(forecast_id);

create table public.forecast_comments (
  id uuid primary key default gen_random_uuid(),
  forecast_id uuid not null references public.forecast_journal(id) on delete cascade,
  user_id uuid not null references public.profiles(id) on delete cascade,
  body text not null check (char_length(body) between 1 and 2000),
  created_at timestamptz not null default now()
);
create index forecast_comments_forecast_idx on public.forecast_comments(forecast_id, created_at, id);

alter table public.forecast_images enable row level security;
alter table public.forecast_comments enable row level security;
-- Access is through the application API.
