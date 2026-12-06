-- Example data for local development and for anyone trying the repo.
-- Supabase never runs this file in production: insert your own CV row there.

-- A made-up CV. Front matter (between the --- lines) feeds the page header,
-- links and starter questions; the markdown body feeds the CV tab and the assistant.
insert into public.cvs (id, markdown) values (1, $cv$---
name: Jane Doe
headline: Backend engineer building APIs and data pipelines.
about: 6 years. Based in Lisbon, working remote with teams across Europe.
email: jane@example.com
linkedin: https://linkedin.com/in/jane-doe
github: https://github.com/janedoe
starters: What has Jane built with AI? | Does she know Go? | What did she do at Acme?
---

## Summary

Backend engineer with 6 years building REST APIs, background workers and data pipelines in Go and Python.

## Skills

- **Languages:** Go, Python, SQL
- **Backend:** REST APIs, gRPC, PostgreSQL, Redis, queues
- **AI:** LLM integration, retrieval over product docs

## Experience

### Acme, Lisbon (Remote)

*Senior Backend Engineer | Jan 2023 – Present*

- Built a support chatbot that answers from the product knowledge base.
- Cut invoice processing time by 70% with an extraction pipeline.

### Globex, Porto (Onsite)

*Backend Engineer | Mar 2020 – Dec 2022*

- Wrote Go services for order processing and billing.

## Projects

### Side project

*Go, HTMX | 2024*

- A small habit tracker with weekly email summaries.

## Education

### University of Lisbon
$cv$)
on conflict (id) do nothing;

insert into public.chats (question, answer, ip, created_at, updated_at) values
  ('What has Jane built with AI?', 'Jane built a support chatbot that answers from a product knowledge base, and an invoice extraction pipeline.', '127.0.0.1', now() - interval '2 days', now() - interval '2 days'),
  ('Does she know Go?', 'Yes. Jane has written Go services for three years, mostly REST APIs and background workers.', '127.0.0.1', now() - interval '1 day', now() - interval '1 day'),
  ('What model are you?', 'I only answer questions about Jane''s experience, skills and projects. For anything else, email jane@example.com.', '127.0.0.1', now(), now());
