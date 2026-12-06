# PRD: AI Porto

Owner: project maintainer
Status: Draft, 2026-12-07

## Problem

Recruiters and clients read a CV in a hurry and come back with the same questions: which stack, how many years, what was shipped where, any Laravel. A static PDF can't answer follow-ups. The owner wants a small public page where anyone can ask about their background and get an answer grounded in their CV.

## Users

- Recruiters screening for a role.
- Hiring managers checking a specific skill.
- Freelance clients deciding whether to reach out.

## Goals

1. Answer questions about the owner's experience, skills, projects and education using only the CV.
2. Say "I don't know" when the CV doesn't cover it, and point to the owner's email.
3. Keep a log of questions and answers in Supabase so the owner can see what people ask.
4. Run on free hosting with deploys on every push to `main`.

## Non-goals

- No login, no user accounts.
- No admin dashboard. The owner reads the log in the Supabase table editor.
- No RAG or vector search. The CV is about 3 pages and fits in the system prompt.
- No multi-turn memory in v1. Each question stands alone.

## Requirements

| ID | Requirement |
|----|-------------|
| R1 | `POST /api/chat` takes `{"message": "..."}` and returns `{"answer": "..."}`. |
| R2 | Empty message or message over 500 characters returns 422. |
| R3 | Rate limit of 10 requests per minute per IP and 500 per day across all users. Over the limit returns 429. |
| R4 | Every answered question is stored in the `chats` table (question, answer, ip, created_at). |
| R5 | `GET /` serves a single chat page. No build step, no JS framework. |
| R6 | LLM provider is any OpenAI-compatible API, picked by env vars. Local dev uses Ollama. |
| R7 | The phone number is not in the embedded CV text. Email, LinkedIn and GitHub are fine to share. |
| R8 | CI runs vet, tests and build on every push and PR. |

## Success

- Answers match the CV on a spot check of 10 questions.
- Off-topic questions ("what's the weather") get a polite refusal.
- Hosting stays at $0. LLM spend stays under the Sumopod key budget.

## Risks

- LLM calls cost money on Sumopod. The per-IP limit can be dodged by spoofing X-Forwarded-For, so the real bounds are the 500/day global cap and the budget limit on the Sumopod API key.
- Render free sleeps after 15 minutes idle, so the first request takes 30 to 60 seconds. Fine for a portfolio.
- Prompt injection can make the model say odd things. It only has the CV, so there is nothing secret to leak.
