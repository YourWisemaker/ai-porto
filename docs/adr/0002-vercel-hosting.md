# ADR 0002: Host on Vercel instead of Render

Date: 2026-12-07
Status: Accepted, supersedes the hosting part of ADR 0001
Decider: project maintainer

## Context

The owner already had Vercel and Cloudflare connected to GitHub and wanted one of them. Cloudflare Workers can't run a Goravel binary and Cloudflare Containers needs the paid plan. Vercel's Go framework preset runs a `main.go` server that listens on `PORT`, which this app already does.

## Decision

- Deploy on Vercel Hobby with the Go preset, project `ai-porto`, auto-deploy from `main`.
- Database is a Supabase project. The app reads one connection URL from `DB_URL`, or `POSTGRES_URL` if the Supabase Vercel integration is installed. Use the pooler URL; the direct host is IPv6 only.
- Vercel has no container start hook, so migrations don't run on deploy. The `chats` table was created once in the Supabase SQL editor with the same schema as the Goravel migration. New tables: run `DB_URL=... go run . artisan migrate` from a laptop.
- `APP_KEY` is optional. `app/appkey` sets a random one per boot because nothing is encrypted and there are no sessions.
- AI config defaults to Sumopod (`https://ai.sumopod.com/v1`, `deepseek-v4-flash`), so production only needs `OPENAI_API_KEY`.
- `GET /up` pings the database so a deploy can be checked without spending LLM credit.
- `render.yaml` and the Dockerfile stay as a fallback host.

## Consequences

- Production env on Vercel: `APP_HOST=0.0.0.0`, `DB_URL`, `OPENAI_API_KEY`.
- The rate limiter's memory store is per instance on Vercel, so limits are looser than on one container. The Sumopod key budget stays the hard cap.
