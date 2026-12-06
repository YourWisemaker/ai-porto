-- The CV the site is about, as markdown with front matter. One row only (id = 1).
-- Edit it in the Supabase table editor; the app picks up changes within 5 minutes.
create table if not exists public.cvs (
  id smallint primary key default 1 check (id = 1),
  markdown text not null,
  updated_at timestamptz not null default now()
);

alter table public.cvs enable row level security;
