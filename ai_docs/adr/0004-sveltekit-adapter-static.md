# ADR-0004: SvelteKit with adapter-static — prerendered marketing pages + SPA

- **Status:** Accepted
- **Date:** 2026-11-06

## Context
The goal is a lightweight frontend that is a pure client of the gateway: no frontend server process, and the same deployable everywhere. A job portal also benefits from search visibility (SRS F20, FR-320, NFR-801). The proposal describes SSR/prerendering "where appropriate".

## Decision
Use **SvelteKit 3** with **`@sveltejs/adapter-static`** configured with `fallback: '200.html'` and `strict: true`. In SvelteKit 3 the adapter options go in the `sveltekit()` plugin in `vite.config.ts`.
- The root layout sets `ssr = false` and `prerender = false`, so the app is a SPA by default.
- The `(marketing)` route group sets `ssr = true` and `prerender = true`, so these pages are full HTML at build time. The group covers landing, about, pricing copy, help/FAQ and legal pages.
- Job detail, organization profile and blog pages are SPA routes. They set title, meta, canonical, Open Graph and **JSON-LD** (`JobPosting`, `Organization`, `Article`) in `<svelte:head>`.
- The server generates `sitemap.xml` (an index) and `robots.txt`. Job covers jobs and organizations, Admin covers the blog, and the gateway routes these files.
- There are no `+page.server.ts` files, server hooks or form actions. Forms use Superforms in SPA mode with Zod, and data comes from the typed OpenAPI client.

## Consequences
- Positive: the frontend is static files served by a tiny Caddy container (or any CDN). There is no frontend runtime, the attack surface is minimal and hosting is cheapest.
- Positive: the SPA talks to the same `/api/v1` surface as any future mobile client.
- Negative: job detail HTML is rendered on the client. Google renders JavaScript and reads JSON-LD, but indexing can be slower, and non-JS crawlers (some social previews) see generic meta. Mitigations: accurate sitemaps with `lastmod`, canonical URLs and prerendered landing pages.
- Revisit trigger: if measured indexing of job pages is insufficient, a new ADR adds `adapter-node` SSR for the `(public)` routes only.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| adapter-node SSR everywhere | Best SEO, but adds a Node server/BFF layer and more runtime to operate |
| Full SPA without prerender | Weakest SEO for landing/marketing pages |
