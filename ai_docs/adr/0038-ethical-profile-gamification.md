# ADR-0038: Ethical gamification of profile progress

- **Status:** Accepted (owner delegation for the U4 slice, 2026-11-26; proposed by the agent under U4, the owner may revert any point at PR review)
- **Date:** 2026-11-26
- **Deciders:** owner (direction, [design doc](../design/findme-expressive.md) §0 and decision F.1), agent (U4)

## Context
The UI/UX audit (`ai_docs/ui-ux-audit.md`, theme T5) found that the seeker dashboard was a row of eight equal buttons with no status and no next step (seeker-05, design-system-18), and that the profile completeness meter showed static text claiming a 60 % threshold the system never enforced (seeker-06). The owner chose Material 3 Expressive with "gamification of profile progress" (design doc §0) and answered F.1: the 60 % of UC-04 becomes advice, never a block.

Constraints:
- FR-203 defines the completeness rule (ten weighted components). The review (design doc §Z, P1 "AGENTS.md compliance") warned that rebuilding the rule in the browser from five lists duplicates business logic and drifts.
- Redis/Valkey and the browser hold no business data (AGENTS.md §4); the dashboard may not invent numbers the API does not give.
- Every animation respects `prefers-reduced-motion` (UI-19, ADR-0036 decision 6); no decorative loop runs longer than 5 s (WCAG 2.2.2).
- No new dependency (AGENTS.md §5): confetti and morphs use CSS, `svelte/motion` and the shape library of ADR-0036.

Gamification can help a first-time job seeker finish a profile, but the common patterns (streaks, leaderboards, countdowns, loss framing, locked rewards) pressure people who are already anxious about finding work. The question is which mechanics FINDME allows and where their data comes from.

## Options considered
1. **Source of the breakdown:** (a) recompute FR-203 in the browser from the profile, educations, experiences, skills and resumes; (b) the user service returns the breakdown it already computes, as `profile_completeness_items` next to `profile_completeness`. Chosen: (b). One rule, one place; the invariant (completed weights add up to the percentage) is testable on both sides.
2. **Tier storage:** (a) store a tier on the profile; (b) derive it in the browser from the percentage. Chosen: (b). A tier is presentation, not a business fact; no migration, no event.
3. **Mechanics:** (a) the full set (points, streaks, ranks, timers); (b) progress, missions, tiers, earned badges, a rolling activity count and a one-time celebration. Chosen: (b), with the rules below.
4. **UC-04 threshold:** (a) enforce > 60 % in the job service; (b) advice only; (c) drop it. Chosen: (b), owner decision F.1.

## Decision
1. **Data.** `GET /users/profile` returns `profile_completeness_items[]` (`key` per FR-203 component, `weight`, `completed`), computed by the user service with the same rule as `profile_completeness`. The dashboard builds its missions from it (`#lib/features/profile/dashboard/missions.ts`): open items only, heaviest first, each linking to the profile anchor that completes it (`#basics`, `#educations`, `#experiences`, `#skills`, `#resumes`). When the breakdown is inconsistent (missing or duplicate component, weights not adding up to 100, completed weights not equal to the percentage), the dashboard shows the server's percentage without a breakdown.
2. **Tiers** (`#lib/features/profile/tiers.ts`, the only place with the thresholds): Mulai below 30 %, Berkembang 30–60 %, Siap Melamar above 60 %, Bintang at 100 %. Siap Melamar is advice: applying is never blocked by completeness (UC-04 revised), and below it the progress card says so ("Kamu sudah bisa melamar kapan saja…"). Badges are only the ones earned: AI skill badges (FR-637), the "Verified Student" badge (FR-804) and "Profil lengkap" at 100 %. Nothing locked is shown.
3. **No pressure mechanics.** No streaks, no "days in a row", no leaderboards or comparison with other seekers, no countdowns or fake urgency, no loss framing. The momentum card counts real activity of the last 7 days from the existing application list (applications sent, and applications whose status an employer updated: the list keeps each application's latest status only, so this counts applications, never individual updates, and the copy says so); a quiet week is stated neutrally with a link to the recommendations. A full page of recent rows is shown as "at least", never extrapolated.
4. **Celebration moment.** Only when a tier threshold is crossed during this session: the first value seen for an account is its baseline (never a celebration on load), a tier celebrates once per session, drops and recoveries stay quiet. The tracker lives in memory only (`dashboard/celebration.ts`). The moment is a Circle → SoftBurst `ShapeMorph`, 20 CSS mini-shape particles (≤ 900 ms, removed after they finish) and a `role="status"` `aria-live="polite"` text that is in the DOM before the crossing. Under reduced motion the shape does not morph and no particle is rendered; the text stays. The percentage counts up with a `Tween` that is instant under reduced motion, and the announcement never waits for it.
5. **Everything dismissible.** Each gamification card (progress, missions, momentum, badges) has a "Sembunyikan" button named after the card; the choice is kept in `localStorage` (try/catch, per browser, not business data) and a "Tampilkan lagi kartu yang disembunyikan" button restores all. Hiding the progress card also stops the celebration, and showing it again replays nothing (a crossing seen while it is hidden only moves the baseline). The celebration closes with "Tutup".
6. **Accessibility.** The percentage is always text next to the ring, never colour or shape alone; the ring is a labelled `progressbar`; no text sits over a shape; missions are ordinary links with at least 48 px rows.

## Consequences
- Positive:
  - The seeker sees status and next steps on the dashboard (closes seeker-05, seeker-06, design-system-18 and T5 for the seeker).
  - The completeness rule exists once, in the user service; the client only presents it.
  - The mechanics stay honest and quiet, and every one of them can be turned off by the viewer.
  - The profile page (design doc §B.7) reuses `MISSION_ANCHORS` and `profileMissions` for its section navigation, so the editor and the dashboard show the same breakdown.
  - UC-04 in the SRS and the `profile_completeness_hint` copy call the 60 % "advice", not a condition (delivered in U4).
- Negative / costs:
  - The profile response grows by ten small items, and the contract gains a required field.
  - The momentum counts read up to 50 rows of applications twice (two sort orders) on the dashboard.
  - A celebration needs the dashboard to have seen the earlier value in the same tab; a seeker who completes the profile without visiting the dashboard first does not get one. That is accepted: a missed celebration is better than one on load.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| Recompute FR-203 in the browser | Duplicates a business rule; five queries; drifts (design doc §Z) |
| Streaks, daily goals, leaderboards | Pressure and comparison for a vulnerable audience; nothing a seeker controls |
| Locked badges as goals | Loss framing; shows what the seeker lacks instead of what they did |
| Celebrate on every dashboard load at a new tier | Not a moment the seeker caused in this session; repetitive |
| Persist the celebration baseline in storage | Turns presentation state into stored state; a reload is a new session by design |
| A confetti or animation library | New dependency; CSS and the shape library are enough |
