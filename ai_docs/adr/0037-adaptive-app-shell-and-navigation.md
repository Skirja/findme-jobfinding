# ADR-0037: Adaptive app shell, navigation model and interaction infrastructure

- **Status:** Proposed (agent decision under the U2 slice; the owner may revert any point at PR review)
- **Date:** 2026-11-25
- **Deciders:** owner (direction, [design doc](../design/findme-expressive.md) §0 and §B.2), agent (U2)

## Context
The UI/UX audit (`ai_docs/ui-ux-audit.md`) found that only the admin area had persistent navigation (`AdminNav`). The seeker, employer and campus layouts rendered their pages with no role navigation at all, so core features (AI tools, assessments, settings, billing) were reachable only through the account dropdown or the dashboard (H-01, T1: design-system-01, seeker-04, employer-01). A seeker needed exactly 3 clicks from Applications to the resume analysis, the NFR-308 limit. Other findings had the same root:
- the header wrapped to two rows at 320 px, and sticky offsets were hard-coded (T8: design-system-02/-03, public-11);
- the header showed "Daftar/Masuk" until the session bootstrap finished, then swapped (design-system-05);
- filter, pagination and selection state was lost on back navigation, because nothing wrote it to the URL (T2, TDD §7.5);
- leaving a form with unsaved changes, or switching language (a full reload), dropped the input without warning (T3);
- a cold load of an SPA route showed a blank page, there was no navigation progress, and page changes had no transition (T13, UI-19).

[ADR-0036](0036-findme-expressive-design-language.md) fixed the tokens, the window-class mapping (decision 7) and the view-transition limits (decision 6), and left the rail, bar and pane behaviour to this ADR. These constraints apply:
- adapter-static SPA: no server hooks, the root layout runs `ssr = false`, and only `(marketing)` is prerendered (ADR-0004, TDD §7.1);
- the CSP is `script-src 'self'` in hash mode, which hashes only SvelteKit's own inline scripts (ADR-0034), so `app.html` cannot carry inline script;
- existing e2e tests lock several selectors: the public `navigation` named "Main" (also in the `mobile` project at 412 px), the single "Ganti tema" button toggling light↔dark, the `link` role of the language switcher, "Menu akun" within 60 Tab stops, the skip link to `#main` ("Langsung ke konten utama"), exactly one `<main>`, and `getByRole('button', { name: 'Masuk' }).last()`;
- no new dependency (AGENTS.md §5).

The review corrections in design doc §Z override §B.2 where they disagree (ThemeToggle, public nav on compact, splash, language switcher name).

## Options considered
1. **Shell structure:** (a) one layout per role area, each with its own navigation; (b) one `AppShell` in the root layout that picks the public or the role frame. Chosen: (b). (a) is how four areas drifted apart in the first place, and it duplicates the top bar.
2. **Compact navigation for role areas:** (a) a hamburger drawer; (b) a bottom bar with at most 4 destinations plus "More"; (c) scrolling tabs. Chosen: (b). (a) hides every destination behind one extra click (NFR-308) and (c) does not scale to the admin's 13 destinations.
3. **Choosing rail or bar:** (a) render both and hide one with CSS; (b) pick one with `MediaQuery` from `svelte/reactivity`. Chosen: (b). (a) duplicates every link in the accessibility tree (Playwright strict mode fails, Tab stops double). Because the role frame never renders during prerender, `MediaQuery` has its real value on the first render and nothing flashes.
4. **Page state across navigation:** (a) a store per page; (b) query parameters through one helper. Chosen: (b), as TDD §7.5 already requires; a store loses the state on reload and cannot be shared as a link.
5. **Cold-load splash:** (a) inline `<style>`/`<script>` in `app.html`; (b) external `static/splash.css` and `static/splash.js`, following `theme-init.js`. Chosen: (b). (a) is blocked by the CSP (§Z P0-6).

## Decision
1. **One shell for every role.** `src/lib/components/shell/AppShell.svelte` is rendered by the root `routes/+layout.svelte` and decides the frame from the session (`#lib/session.svelte.ts`) and `roleArea(pathname, role)` from `#lib/nav.ts`:
   - **Public frame** (marketing, public, auth pages, and every page while signed out): `TopAppBar`, the public navigation named "Main", one `<main id="main">` and the footer.
   - **Role frame** (`/seeker`, `/employer`, `/campus`, `/admin`, the shared signed-in pages such as messages, notifications and account, and the public pages that are a destination of the role's own navigation, such as `/jobs` and `/jobs/[slug]` for a seeker, when `roleArea()` is true): `TopAppBar`, `NavRail` or `NavBar`, the role `Fab`, and one `<main id="main">`, with no footer.
   - **Held frame.** On a page whose frame depends on the session (`claimedByRole(pathname)`: some role's `roleArea()` covers it) the shell renders only the top app bar and an empty `<main>` until the session bootstrap ends, behind the splash, so a signed-in seeker who cold-loads `/jobs` never sees the public frame swap for the rail. Role areas already wait in their guards; every other page renders at once. *Amended in U3:* the frame is held only when the browser carries the session hint (see *Amendment U3* below); guests and crawlers get the public frame at once.
   - The area layouts (`routes/{seeker,employer,campus,admin}/+layout.svelte`) render no navigation of their own. `AdminNav` is replaced by the admin rail, which still satisfies UI-06 ("sidebar navigation").
2. **Window classes** (ADR-0036 decision 7, design doc §B.1):

   | Class | Width | Navigation (role frame) | Content |
   |---|---|---|---|
   | Compact | < 768 px (from 320 px) | top app bar + bottom bar (≤ 4 + "More") + FAB | 1 pane, 16 px margin |
   | Medium | 768–1023 px | collapsed rail, 88 px, icons with labels | 1 pane, 24 px margin |
   | Expanded | 1024–1279 px | rail, collapsible; collapsed by default | 2 panes where a page defines them |
   | Large | ≥ 1280 px | rail, collapsible; expanded (264 px) by default | list-detail or supporting pane |

   - The viewer's own rail choice is stored in `localStorage` inside try/catch and wins over the default. It is a per-viewer convenience, so an empty or blocked storage falls back to the default. "Expanded by default from 1024 px" in ADR-0036's table is refined here to "expandable from 1024 px", because an expanded 264 px rail leaves too little room for two panes below 1280 px (design doc §B.2).
   - The public frame never uses a rail or a bar. Its "Main" navigation stays visible at every width; on compact it is one horizontally scrolling row under the top bar, never a sheet (§Z P0-2).
3. **DOM order, locked by tests.** Skip link → `TopAppBar` (logo, public "Main" nav in the public frame, `LanguageSwitcher`, `ThemeToggle`, messages, notifications, `AccountMenu`) → `NavRail` or `NavBar` (`<nav>` outside `<main>`) → one `<main id="main">` → footer (public frame only).
   - The rail sits on the left through CSS grid areas, not through DOM order, so the Tab count to "Menu akun" stays under 60 (TC-NFR-302).
   - `LanguageSwitcher` and `ThemeToggle` are rendered **once**, always in the top bar.
   - `ThemeToggle` stays one `button` named "Ganti tema" that toggles light↔dark, with a tooltip naming the current theme. The "System" choice lives in the settings pages (§Z P0-1).
   - `LanguageSwitcher` stays an `<a>` (role `link`). On compact it shows a chip whose accessible name starts with its visible text and contains the language name (for example "ID · Bahasa Indonesia", WCAG 2.5.3). While a switch is pending it carries `aria-disabled="true"`, and it awaits `confirmLeave()` (decision 7) before it changes the locale.
4. **Top app bar.**
   - One row at 320 px. The background is solid `surface`, and becomes `surface-container` with `shadow-e2` once the page scrolls (an IntersectionObserver sentinel). No translucent or `backdrop-blur` background (ADR-0036 decision 2).
   - The account actions (messages, notifications, `AccountMenu`) sit in one box whose minimum width is that of its widest state, and show a neutral skeleton of that width until the session bootstrap ends, so "Daftar/Masuk" never flashes in for a signed-in user and the controls to its left do not move (CLS).
   - `AccountMenu` is reduced to a header (the role and the masked email; the session carries no name), links (`<a href>`) to the dashboard, account and settings, and the "Keluar" menu item (H-01, auth-comms-21). Settings is `/seeker/settings` for a seeker and the notification preferences (`/notifications/preferences`), the settings page every role has, for the other roles.
   - `AppShell` writes `--header-h` and `--bottom-bar-h` on `documentElement` from a `ResizeObserver`; `layout.css` defaults both to 64 px. Every sticky element uses `top-(--header-h)`. `scroll-padding-bottom` and the padding of `<main>` include the bottom bar and, while the compact FAB shows, the FAB (`--fab-clearance`, set by `Fab`), so focus is never hidden under the bar or the FAB (WCAG 2.4.11). The FAB sits in its own `<aside>` landmark (`m.shell_nav_quick_action()`), outside `<main>` and the bar, and hides while the virtual keyboard is open (the visual viewport, unzoomed, is below 75 % of the layout height, so a pinch zoom never hides it).
   - Every icon-only button of the shell carries a tooltip with its accessible name, through the shared `IconButton` pattern (`#lib/components/patterns`); `Tooltip.Provider` is mounted once in the root layout (design-system-22). The icon-only buttons inside feature pages adopt `IconButton` in the slice that owns them (see Follow-ups). In the collapsed rail every item shows its full label in a tooltip, because a long label is cut off at 88 px; at 320 px the bottom-bar labels step down to the label-small size so they fit.
5. **Navigation model** (`src/lib/nav.ts`, the single source of every role's destinations):
   - Types: `Role = 'seeker' | 'employer' | 'campus' | 'admin'`; `NavItem = { id, href, icon, label, badge?: 'messages' | 'notifications', bar?: true }` with an unlocalized `href`, a `@lucide/svelte` icon and a Paraglide `label` function; `NavGroup = { id, label?, items }`.
   - Functions: `navFor(role)` (the rail groups), `barItemsFor(role)` (the ≤ 4 bar items; everything else is in the "More" sheet), `fabFor(role)` (the FAB or `null`), `isCurrent(pathname, href)` and `roleArea(pathname, role)`.
   - `isCurrent` is a path-prefix match where only the longest matching item is current, so `/employer` is not current on `/employer/jobs`. The current item carries `aria-current="page"`, a bold label besides its tonal pill (the pill alone is under 3:1 against the rail), and `forced-colors: active` draws an outline on it. When the current page is in the "More" sheet, the name of the "More" button says so ("Lainnya, termasuk halaman ini").
   - Badges come only from the queries the messages link and the notification bell already use. No endpoint is added.
   - Labels follow `ai_docs/glossary-id.md` (the role overview is *Dasbor* / *Dashboard*). No label starts with "Masuk".
   - Landmarks: the rail is `<nav aria-label={m.shell_nav_role()}>`, the bottom bar `<nav aria-label={m.shell_nav_bottom()}>`, and the public navigation keeps the name "Main".
   - The "More" sheet is modal: focus is trapped, Esc closes it and focus returns to the "More" button.

   | Role | Bottom bar (≤ 4 + More) | Rail groups | FAB |
   |---|---|---|---|
   | Seeker | Dashboard, Search jobs, Applications, Messages | **Main**: Dashboard, Search jobs, Applications, Saved (with saved searches), Messages · **Grow**: Profile, Recommendations, Assessments, Resume analysis, Career guide, Campus · **Account**: Notifications, Settings | none |
   | Employer | Dashboard, Jobs, Applicants, Messages | **Main**: Dashboard, Jobs, Applicants, Talent pool, Messages · **Business**: Analytics, Billing & plans · **Organization**: Profile & members | Create job (extended in the rail, 56 px on compact) |
   | Campus | Dashboard, Students, Internships, Organization | **Main**: Dashboard, Students, Internships · **Organization**: Organization profile | Post internship |
   | Admin | Dashboard, Reports, Jobs, Users | **Overview**: Dashboard, Analytics · **Moderation**: Reports, Jobs, Reviews, Organizations · **Users** · **Content**: CMS · **Business**: Billing, Plans, Transactions · **System**: Logs | none |

   The exact `href`s live in `nav.ts`. Campus applicants are reached from an internship, because `/campus/applicants` has no index route. The saved searches are a tab of the "Saved" page, so `/seeker/saved/searches` marks "Saved" as current. The admin labels are *Lowongan*, *Organisasi*, *Langganan*, *Paket* and *Transaksi*; the billing pages keep their own tabs for the same three pages.
6. **Reach (NFR-308).** Every destination of `navFor(role)` is one click away from any page of the role frame (rail) or at most two on compact (bar, or "More" then the item). Every main feature is therefore reachable within 3 clicks from the role's dashboard; TC-NFR-308 walks every role's destinations.
7. **Page header and URL state.**
   - `PageHeader` (`{ title, description?, actions?, back? }`) renders the page's only `<h1>` as `text-headline-lg`. `back` is `{ href, label }`, and its `href` comes from `backHref(fallback)`.
   - `urlState` (`#lib/url-state.svelte.ts`) reads typed query parameters through a schema-like spec and writes them with `goto(url, { replaceState, keepFocus, noScroll })`. Filters, pagination, tabs and the selected item of a list-detail page live in the URL (TDD §7.5). An invalid value falls back to its default, and defaults are left out of the URL.
   - `backHref(fallback)` returns the previous in-app URL, query included, when it belongs to the same area; otherwise it returns `fallback`. A back link therefore restores the list the user came from.
8. **Unsaved-changes guard** (`#lib/unsaved.svelte.ts`).
   - `unsavedGuard(isDirty, opts?)` registers `beforeNavigate` and `beforeunload` while the component lives. An in-app navigation with dirty input is cancelled and a confirmation dialog (`UnsavedDialog`, built like `ConfirmAction`: it names what is lost, and "Batal" is present and focused first) asks before leaving; confirming repeats the navigation. Closing the tab or reloading shows only the browser's native prompt.
   - `confirmLeave(): Promise<boolean>` asks the same question for flows outside SvelteKit navigation. The language switch is one: `setLocale()` reloads the page.
   - A guard stops asking once its form has saved (`isDirty()` turns false).
   - `flushOnNavigate()` is called once by the root layout: `onNavigate` runs `flushPendingUndo()` so a pending `undoToast` commits before the page changes. `onNavigate` runs only for navigations that go ahead, so a navigation the unsaved guard holds (or the user then cancels) commits nothing, and a query or hash change on the same page (a `urlState` write) commits nothing either. It is never wired to `visibilitychange`; a closed tab drops the pending action, which is the safe direction (TDD §7.6).
9. **View transitions** (UI-19; limits from ADR-0036 decision 6). `setupViewTransitions()` is called once from the root layout and uses `onNavigate` with `document.startViewTransition`:
   - a fade-through of at most 250 ms in total: the outgoing page fades out, then the incoming page fades in while it scales from 0.92 to 1 (design doc §A.6);
   - the top app bar (`app-header`) and the role navigation (`app-nav`, rail or bar) carry fixed `view-transition-name`s whose groups and images do not animate, so the chrome that both pages share stays still instead of fading and scaling with the root;
   - skipped on the first load, under `prefers-reduced-motion: reduce`, when `document.startViewTransition` is missing, and when only the query or hash changes on the same route (for example a `urlState` write);
   - the callback waits only for `navigation.complete`, never for data; pointer or key input during the transition calls `skipTransition()` (INP);
   - at most 3 named elements per page: the two fixed chrome names, plus at most one `view-transition-name` set only on the element that was activated.
10. **Navigation progress.** `NavProgress` is a 4 px linear (wavy) indicator under the top bar. It appears only after `navigating` has lasted 150 ms, is a `progressbar` named by `m.shell_loading_page()`, and pulses its opacity under reduced motion.
11. **Splash for the SPA cold load.** `app.html` holds a minimal decorative, `aria-hidden` splash (a library shape and the logo) styled by `static/splash.css` and controlled by `static/splash.js`.
    - It shows only for the SPA fallback page (`200.html`). Prerendered marketing pages hide it, so their LCP and `marketing-prerender.e2e.ts` are unaffected (§Z P0-6).
    - `AppShell` calls `hideSplash()` (`src/lib/components/shell/splash.ts`) once its frame is decided (at mount, or after the session bootstrap on a held page), which removes it.
    - Under reduced motion the splash does not animate.
    - *Amended in U3:* switched on, it stays transparent for 1 s and then fades in over 150 ms, except on a browser with the session hint, where it shows at once; once the delayed splash has started to show it stays at least 400 ms (see *Amendment U3* below).

## Amendment U3 (2026-11-26): cold-load performance of the public funnel
**Status:** Proposed (agent, U3; the owner may revert at PR review).

**Measured problem.** Lighthouse (`tests/perf/lighthouse/run.mjs`, mobile, simulated slow 4G, 4× CPU, same stack and seed, 2 runs each) on `main` at `bac2957` (U2 merged) gave `/` 1 055 / 1 054 ms, `/jobs` 4 846 / 4 903 ms and the job detail 4 911 / 4 919 ms, against the U1 numbers 909 / 1 158 / 4 880 ms (`ai_docs/design/baseline.md`). The U3 branch before this amendment (`3e0779a`) gave 1 205 / 1 204 ms, 5 396 / 5 370 ms and 5 321 / 5 320 ms.

**Root causes (verified on the reports).**
1. *The splash became the first contentful paint.* Lighthouse's simulation (Lantern) has two ways to estimate LCP. When the LCP element is painted in the first contentful paint, it uses the first-paint graph (render-blocking requests only). When the LCP element is painted later, it uses the whole graph before LCP: every script, fetch, font and layout task. Before U2 the `/jobs` header text was the first contentful paint. Decision 11 shows the splash wordmark at once on every SPA route, so the first contentful paint moved to the splash and `/jobs` was estimated on the whole graph: about 1.2 s became about 4.9 s. A Lighthouse run that only blocked `splash.js` measured `/jobs` at 1 363 ms again.
2. *The held frame and the API client waited for `/auth/refresh` and `/auth/me` for everyone,* including visitors who never signed in. That puts one more round trip in front of the public data. In the simulation it is small next to (1), because a guest's refresh answers `401` at once.
3. *U3 pulled zod into the root layout.* `features/auth/next.ts` started importing `selfServiceRoles` from `features/auth/schemas.ts`. The account menu in every top app bar imports `next.ts`, so zod and the auth form schemas (about 25 KB gz) loaded on every page.
4. *U3's root stylesheet crossed a TCP round trip.* The new utilities of the U3 pages grew `0.css` from 28.7 KB to 30.1 KB on the wire. Lantern's render-blocking estimate for it went from 452 ms to 603 ms. That is the whole `/` difference to `main` (1 055 → 1 205 ms), and it is the same floor on every page: `/about` also measures 1 208 ms. The skeleton's own `<style>` also added one more render-blocking stylesheet to the prerendered landing.

**Decisions.**
1. *Session hint.* `localStorage["findme.session.hint"] = "1"` is written when the session becomes authenticated (bootstrap or sign-in). It is removed whenever the session is cleared: logout, a bootstrap or refresh that finds no valid cookie, or a failed restore. It is a boolean flag only. It holds no token, user id, email or role, it is never sent to the server, and it grants nothing: the HttpOnly refresh cookie stays the only credential (ADR-0009, TDD §5.1). A blocked or failing storage reads as "no hint". Tabs share it through `localStorage`, so a logout in one tab removes it for all of them; that logout also revokes the refresh cookie.
2. *Hold only with the hint.* `AppShell` holds the frame (decision 1) only while `session.status === 'loading'` **and** the hint is present. A stale hint (the cookie expired) still resolves to the public frame, as before, and the hint is then removed.
3. *Guest reads.* Without the hint, the API client does not wait for the bootstrap for the anonymous-safe GETs of the public funnel: `/jobs`, `/public/jobs/{slug}`, `/categories`, `/organizations/by-slug/{slug}`, `/organizations/{organization_id}/reviews`, `/content/blog` and `/content/blog/{slug}`. The contract serves each of them without a token, and they go out at once without one (TDD §7.4). Every other request, and every request on a hinted browser, still waits. So a protected endpoint is never sent without the token the bootstrap would have restored. If the bootstrap, or a sign-in during it, then finds a session after all, the session tells the root layout. The layout (`refetchGuestReads` in `#lib/api/query.ts`) first cancels the queries still on their first fetch, then invalidates every query, so the active ones, including a guest read that was still unanswered, are read again with the token and per-user fields such as `is_saved` are correct. Invalidating alone is not enough: TanStack Query reuses a running fetch of a query that has no data yet instead of starting a new one.
4. *Splash after 1 s* (decision 11). Switched on, the splash stays transparent for 1 s and then fades in over 150 ms. A cold load that is ready within the 1 s response-time limit needs no loading feedback. It never flashes the splash, and the page's own text stays its first contentful paint. A slower load still gets the splash, and once it has started to show, `hideSplash()` keeps it for at least 400 ms (`SPLASH_MIN_SHOWN_MS`), so a load that ends just after 1 s does not blink a half-faded splash. The wait is for browsers without the session hint only. With the hint, `static/splash.js` marks the splash `data-hint` and it shows at once, as before U3, because the shell holds its frame behind it (decision 2): a transparent splash would let the held top app bar show and then cover it, and it would swallow clicks on it.
5. *No form code in the shell.* `selfServiceRoles` moved to `features/auth/roles.ts`, which has no zod; `next.ts` and `schemas.ts` import it from there. TC-NFR-807 walks the static imports of the root layout and fails if any of them reaches zod, Superforms or Formsnap. The skeleton shimmer moved from the component's `<style>` into `routes/layout.css`, so the skeleton adds no stylesheet of its own.

**Result.** Same stack and seed, web image rebuilt from the branch at `3015533`, `pnpm db:reset`, 2 runs: `/` 1 205 / 1 205 ms, `/jobs` 1 337 / 1 205 ms (five runs of the fix gave 1 205–1 338 ms), job detail 5 312 / 5 305 ms. See `ai_docs/design/baseline.md`, *After U3*.

**Consequences and what is still open.**
- A signed-in user whose browser has no hint yet gets the public frame on `/jobs` and `/jobs/[slug]`, which switches to the role frame once the bootstrap ends. This happens on the first load after this release, or always when storage is blocked. It is the flip that decision 1 avoids, now limited to that load. On that load the user's guest reads are fetched again with the token. A job detail read twice in that window counts one view for the IP and one for the user (API §6.4: one view per viewer per day).
- `/` stays at about 1.2 s. That is +14 % against `main` and +33 % against U1's 909 ms, though the U1 note itself calls its `/` gain partly noise. The cause is the size of the one root stylesheet (cause 4). The fix is to bring it back under about 28.9 KB on the wire, for example by moving area-only utilities out of the root stylesheet. That is outside this amendment.
- The job detail's LCP element is the description, painted after `GET /public/jobs/{slug}`. It stays on the whole-graph estimate, about 5.3–5.5 s, above U1's 4 880 ms. The route loads about 368 KB of script before it can render the job. About 45 KB gz of that is form code a guest never uses: zod (also used by the URL filter parser `job-search/params.ts`), Superforms and the form field components, pulled in by `ReportButton`, `ApplyPanel` → `ApplyForm` and `SaveJobButton`. Follow-up: load the report dialog and the apply form on demand, and parse URL filters without zod.

## Consequences
- Positive:
  - Every role has persistent, current-marked navigation with the same structure, and destinations are defined once in `nav.ts`.
  - The top bar fits 320 px, sticky offsets follow the real header height, and focus is never hidden by the bottom bar or the FAB.
  - List state survives back navigation and reload; unsaved input survives an accidental click or a language switch.
  - Cold loads, slow navigations and page changes give feedback without adding a dependency or loosening the CSP.
- Negative / costs:
  - The shell touches every page: Tab counts, landmark counts and `nth()` selectors in e2e tests can move. The tests named in Context must stay green without selector changes.
  - The language switch and every guarded form gain one confirmation step when input is dirty.
  - A view transition blocks pointer input for up to 250 ms; it is skipped on input to protect INP.
  - Removing `AdminNav` touches `features/admin` (owned by U6) as a minimal touch recorded in the U2 PR.
- Follow-ups:
  - U3–U6 move each page's heading into `PageHeader`, adopt `urlState` for their lists and `unsavedGuard` for their forms, and add list-detail or supporting panes per area (design doc §B.3–§B.14).
  - FAB menus (employer: create job, invite candidate, invite teammate) are a design follow-up, not part of U2.
  - The icon-only buttons in feature pages move to `IconButton` in their owning slice: U4 `features/chat/ConversationView.svelte` (archive, block, attach, send), `features/notifications/NotificationItem.svelte` (delete), `features/profile/EntryList.svelte` (edit, delete) and `features/profile/SkillsSection.svelte` (remove); U5 `features/jobs-manage/JobActions.svelte` and `features/organization/PhotoGallery.svelte` (delete).

## Alternatives considered
| Option | Why not chosen |
|---|---|
| A layout and nav component per role area | How the areas drifted apart; duplicates the top bar and the rules |
| Both rail and bar in the DOM, one hidden by CSS | Duplicate links break Playwright strict mode and double the Tab stops |
| Hamburger drawer on compact | Every destination costs an extra click (NFR-308); hidden navigation |
| Public "Main" nav moved into a sheet on compact | Breaks the `mobile` project of `i18n-theme.e2e.ts` (§Z P0-2) |
| ThemeToggle as a three-option menu | Breaks TC-UI-1203, TC-UI-1204 and TC-NFR-302 (§Z P0-1) |
| Per-page stores for filters and pagination | Lost on reload, not shareable, contradicts TDD §7.5 |
| Inline splash markup with `<style>`/`<script>` in `app.html` | Blocked by the hash-mode CSP; covers prerendered pages and hurts their LCP |
| A router or page-transition library | New dependency; `onNavigate` with same-document View Transitions covers it |
