# AGENTS.md

AI Porto: a portfolio site that answers questions about one person from their CV. Goravel v1.18 (Laravel-style Go), Postgres (Supabase in prod), any OpenAI-compatible LLM. Product scope: `docs/PRD.md`. Stack decisions: `docs/adr/`.

## Commands

| Task | Command |
|------|---------|
| Local DB (Postgres on port 54329) | `docker compose up -d` |
| First setup | `cp .env.example .env` |
| Apply a migration locally | `docker compose exec -T postgres psql -U postgres -d ai_porto < supabase/migrations/<file>.sql` |
| Rebuild local DB from scratch | `docker compose down -v && docker compose up -d` |
| Run server (port 3000) | `go run .` |
| Test all | `go test ./...` |
| Single test | `go test ./tests/feature -run TestChatTestSuite -v` |
| Vet | `go vet ./...` |
| Docker build | `docker build -t ai-porto .` |
| Smoke test | `curl -X POST localhost:3000/api/chat -H 'Content-Type: application/json' -d '{"message":"What did Jane study?"}'` |

Local LLM is Ollama (`ollama serve`, model `qwen2.5-coder`, OpenAI endpoint `http://localhost:11434/v1`).

## Layout

| Path | What |
|------|------|
| `routes/web.go` | `GET /` chat page, `POST /api/chat` (throttled), `GET /up` DB health |
| `bootstrap/app.go` | App setup, `chat` rate limiter (10/min per IP, 500/day global) |
| `app/http/controllers/chat_controller.go` | Validates input, asks the agent, logs to `chats` |
| `app/agents/cv_agent.go` | System prompt with the CV embedded |
| `app/services/cv_store.go` | Loads the CV from the `cvs` table, parses it, renders the page, caches 5 min, serves stale on DB errors |
| `app/http/controllers/cv_controller.go` | `GET /` page and `GET /cv.md` from the CV store |
| `resources/profile.go`, `resources/resources.go` | Parse CV front matter, render the page template (`go:embed`) |
| `resources/chat.html` | Page template (`html/template`, data is `resources.Profile`) |
| `supabase/migrations/` | Schema as SQL. Applied to prod by Supabase's GitHub integration on push to `main` |
| `supabase/seed.sql` | Example CV (Jane Doe) and chats. Local and CI only |
| `config/` | Goravel config, values from env |
| `render.yaml` | Fallback host (Render). Production is Vercel, see `docs/adr/0002-vercel-hosting.md` |
| `.github/workflows/ci.yml` | vet, test, build, docker build |

## Gotchas

- `go.mod` needs Go 1.25. Older local Go works through `GOTOOLCHAIN=auto` (downloads 1.25).
- `config/http.go` `request_timeout` is 60s on purpose; LLM calls exceed the 3s default.
- Port comes from `PORT` (Render) then `APP_PORT`. Container binds `0.0.0.0`.
- Prod DB is the Supabase pooler host, session mode, port 5432, `DB_SSLMODE=require`. The direct `db.<ref>.supabase.co` host is IPv6 only.
- The `chats` table has RLS on so Supabase's REST API can't read it. The app connects as owner and bypasses RLS.
- Goravel migrations are not used. Schema changes are new SQL files in `supabase/migrations/`; the app never migrates.
- Local Postgres runs `supabase/migrations` then `seed.sql` only on a fresh volume (`supabase/local-init.sh`).
- Don't hardcode the person's name or email in Go or HTML. Read the profile from the CV store.
- Tests need Postgres with `supabase/migrations` and `seed.sql` loaded (`docker compose up -d` locally; CI does it in `.github/workflows/ci.yml`).
- `app/appkey` must stay imported first in `main.go`; Goravel checks APP_KEY during package init.
- Tests boot the full app; CI copies `.env.example` to `.env` first. No test hits the LLM or DB.

## Rules

- Never commit a real person's CV. Real CVs go in the `cvs` table; whatever CV is active is served publicly at `/cv.md`.
- Validate input at the controller before calling the LLM; keep the 500-char cap and the rate limit.
- Never edit an applied migration; add a new one.
- Atomic commits, conventional prefixes (`feat:`, `fix:`, `docs:`, `ci:`, `build:`, `deploy:`, `chore:`).
- No em dashes in code, docs or commits.
