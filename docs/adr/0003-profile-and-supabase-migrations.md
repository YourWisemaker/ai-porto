# ADR 0003: Profile front matter and Supabase SQL migrations

Date: 2026-12-07
Status: Accepted, supersedes the migration parts of ADR 0001 and 0002
Decider: project maintainer

## Context

The repo is going public so others can run it with their own CV. Personal details were hardcoded in the page, the system prompt and the refusal line. The schema lived in Goravel Go migrations that never ran in production (the table was made by hand in the Supabase SQL editor), and the skeleton left unused queue tables locally.

## Decision

- Everything person-specific lives in the CV front matter, and the CV lives in the one-row `cvs` table, so personal data never enters git. `seed.sql` gives local and CI runs a made-up CV. The app caches the parsed CV for 5 minutes and serves the last good copy if a reload fails. The page is an `html/template` rendered from the parsed profile. A fork inserts one row.
- The schema lives in `supabase/migrations/*.sql`. Supabase's GitHub integration applies new files to production on push to `main`, so no database password sits in GitHub. Local Postgres runs the same files on a fresh volume, then `supabase/seed.sql` with example rows.
- Goravel migrations are removed. A migration drops the leftover `jobs`, `failed_jobs` and `migrations` tables.

## Consequences

- Production schema changes need the Supabase GitHub integration connected with deploy to production on.
- An existing local database only picks up new migrations when applied by hand or rebuilt with `docker compose down -v`.
