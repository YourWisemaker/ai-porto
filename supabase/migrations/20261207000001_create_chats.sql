-- Question log for the chat assistant. One row per answered question.
create table if not exists public.chats (
  id bigserial primary key,
  question text not null,
  answer text not null,
  ip varchar(45) not null,
  created_at timestamp(0) with time zone,
  updated_at timestamp(0) with time zone
);

-- Supabase exposes the public schema over its REST API. RLS with no policies
-- blocks anon access; the app connects as the owner and bypasses it.
alter table public.chats enable row level security;
