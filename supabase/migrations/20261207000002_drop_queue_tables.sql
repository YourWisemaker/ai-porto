-- The Goravel skeleton created queue and migration bookkeeping tables. The app
-- has no queue and the schema now lives in supabase/migrations, so drop them.
drop table if exists public.jobs;
drop table if exists public.failed_jobs;
drop table if exists public.migrations;
