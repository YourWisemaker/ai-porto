# AI Porto

A portfolio site that answers questions about one person from their CV, plus a full CV page with an ATS-friendly PDF download.

Goravel (Go), Postgres on Supabase, any OpenAI-compatible LLM (Sumopod in production, Ollama locally), deployed on Vercel.

- Product: [docs/PRD.md](docs/PRD.md)
- Decisions: [docs/adr/](docs/adr/)
- Agent notes: [AGENTS.md](AGENTS.md)

## Use it for your own CV

The CV lives in the database, in the one-row `cvs` table, so it never enters git. Locally you get a made-up example (Jane Doe) from `supabase/seed.sql`.

1. Write your CV in the same format as the example in `supabase/seed.sql`:
   - The front matter (between the `---` lines) holds your name, headline, email, links and the starter questions on the chat page.
   - The body is plain markdown: `## Section`, `### Company or project`, an `*Role | Dates*` line, then `- ` bullets. The CV tab and the assistant both read it.
2. Put it in the `cvs` table, row `id = 1`:
   ```sql
   insert into public.cvs (id, markdown) values (1, $cv$...your markdown...$cv$)
   on conflict (id) do update set markdown = excluded.markdown, updated_at = now();
   ```
   Run it in the Supabase SQL editor for production, or with `psql` locally. Later edits can go through the Supabase table editor; the site picks them up within 5 minutes.
3. Leave out anything you don't want public, like a phone number. The CV is served at `/cv.md`.

## Run locally

Needs Go 1.25 (or older Go with `GOTOOLCHAIN=auto`), Docker, and [Ollama](https://ollama.com) with `qwen2.5-coder` pulled.

```bash
docker compose up -d      # Postgres on 54329, runs supabase/migrations + supabase/seed.sql on first start
cp .env.example .env
ollama serve &            # local LLM
go run .                  # http://localhost:3000
```

Test: `go test ./...`

`supabase/seed.sql` adds the example CV and a few example chat rows for local work. Production never runs it.

## Database changes

The schema lives in `supabase/migrations/` as plain SQL, one file per change, named `YYYYMMDDHHMMSS_what_it_does.sql`.

1. Add a new migration file. Never edit one that already ran.
2. Apply it locally: `docker compose exec -T postgres psql -U postgres -d ai_porto < supabase/migrations/<file>.sql` (or `docker compose down -v && docker compose up -d` to rebuild from scratch).
3. Push to `main`. Supabase's GitHub integration applies new migrations to production.

## API

- `POST /api/chat` with `{"message": "..."}` returns `{"answer": "..."}`. 422 for empty or over 500 characters, 429 over 10 requests a minute per IP or 500 a day in total, 502 if the LLM fails. Every answered question goes into the `chats` table.
- `GET /cv.md` returns the CV body. `GET /up` checks the database.

## Deploy (Vercel + Supabase)

1. Supabase: create a project. In Project Settings > Integrations, connect this GitHub repo and turn on deploy to production, so migrations apply on push to `main`.
2. Vercel: import the repo (Go preset). Install the Supabase integration and link the project; it sets `POSTGRES_URL`, which the app reads.
3. Vercel env vars: `APP_HOST=0.0.0.0` and `OPENAI_API_KEY` (an OpenAI-compatible key). Optional: `OPENAI_BASE_URL` and `AI_MODEL` (defaults are Sumopod and `deepseek-v4-flash`).
4. Insert your CV row (see above).
5. Push to `main`. Check `/up` returns `{"db":"ok"}`, then ask a question.

`render.yaml` and the Dockerfile also work if you'd rather run it as a container.

## License

MIT. See [LICENSE](LICENSE).
