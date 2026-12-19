drop table if exists public.forecast_comments;
drop table if exists public.forecast_images;
drop index if exists public.forecast_community_feed_idx;
alter table public.forecast_journal
  drop column if exists published_at,
  drop column if exists moderation_status,
  drop column if exists is_public,
  drop column if exists title;
