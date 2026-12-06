# ADR 0001: Goravel, Supabase Postgres, OpenAI-compatible LLM, Render free tier

Date: 2026-12-07
Status: Accepted
Decider: project maintainer

## Context

AI Porto is a small public chat page that answers questions from the owner's CV (see `docs/PRD.md`). It needs a backend, a place to log questions, an LLM, and hosting. Hosting budget is $0 a month. LLM usage is paid through Sumopod with a budget cap on the key.

## Decision

1. **Framework: Goravel v1.18.** Laravel-style structure (routes, controllers, migrations, artisan) in Go. It ships an AI facade with an OpenAI driver and a Postgres driver, so the chat call and the DB layer need no extra libraries. One static binary, small Docker image, fast cold start on free hosting.
2. **Database: Supabase Postgres.** Free tier, Postgres we already know, table editor to read the log. The app talks to it as plain Postgres through Goravel's ORM. No Supabase SDK.
   - Connect through the Supabase pooler (`*.pooler.supabase.com`, session mode, port 5432, user `postgres.<project-ref>`). The direct `db.<ref>.supabase.co` host is IPv6 only and Render free can't reach it. Session mode avoids prepared statement errors that transaction mode (6543) causes with pgx.
   - `sslmode=require` in production, `disable` locally. Set by `DB_SSLMODE`.
3. **LLM: any OpenAI-compatible API, chosen by env.** `OPENAI_BASE_URL`, `OPENAI_API_KEY`, `AI_MODEL`. Sumopod AI (`https://ai.sumopod.com/v1`, `gpt-4o-mini`) in production, Ollama locally. Swapping provider is an env change, no code change.
4. **CV in the system prompt, no RAG.** The CV is about 3 pages. Stuffing it into the prompt is simpler and more accurate than chunking and embeddings at this size. (Superseded by ADR 0003: the text now lives in the `cvs` table.)
5. **Hosting: Render free web service, Docker runtime,** defined in `render.yaml`. Auto-deploys on push to `main`. Fly.io and Railway dropped their free tiers; Koyeb free is the fallback if Render changes terms. Cloudflare was considered: Workers can't run a Goravel binary, and Cloudflare Containers needs the paid Workers plan, so it doesn't fit the $0 budget.
6. **CI: GitHub Actions** runs `go vet`, `go test`, `go build` and a Docker build on push and PR. Render uses `autoDeployTrigger: checksPass`, so a push to `main` deploys only when CI is green.

## Consequences

- Cold start of 30 to 60 seconds after Render sleeps. Acceptable for a portfolio.
- Migrations run on container start (`./main artisan migrate --force` before the server). One table, idempotent, so this is safe for a single instance.
- Updating the CV means editing the `cvs` row (ADR 0003).
- If the CV grows past a few thousand tokens or more documents are added, revisit RAG with pgvector on the same Supabase project.
