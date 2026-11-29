# ADR-0036: FINDME Expressive design language and token strategy

- **Status:** Accepted (owner 2026-11-25)
- **Date:** 2026-11-25
- **Deciders:** owner (design direction, [design doc §0](../design/findme-expressive.md#0-keputusan-owner-2026-11-25)), agent (U1 implementation and calibration)

## Context
The UI/UX audit (`ai_docs/ui-ux-audit.md`, 141 findings in 15 themes T1–T15, 12 unique High) found that the web app has no design language of its own. SRS UI-16 only said "friendly and colorful (Duolingo-inspired), teal primary, orange accent". The audit traced these problems back to that gap:
- colours were picked per feature (raw `emerald-*`/`amber-*` for status, `--accent` = orange, so hovered menus lit up orange), and there were no semantic success/warning/info roles (design-system-08, -09, -14);
- the focus ring was `ring/50`, about 1.6:1 against the page (design-system-16);
- buttons were 32 px, and icon buttons and checkboxes were under 44 px on phones (T7);
- radius, type sizes and shadows had no scale, so every page made up its own `<h1>` and card (design-system-11, -14);
- there were no motion tokens or reduced-motion rules, only ad-hoc Svelte transitions (T13).

The owner chose Material Design 3 Expressive as the direction: shape first, large type, micro-animation and gamified profile progress (design doc §0). The stack stays as it is: Tailwind CSS v4, shadcn-svelte with Bits UI, Svelte 5, with no new runtime dependency and no second CSS framework (AGENTS.md §4). These points were open:
- how M3 (a token system built for Android/Compose and for `@material/web` Lit components) maps onto Tailwind and shadcn;
- whether colours are generated at runtime (dynamic colour) or fixed;
- how the M3 shapes and their morphs get into a web app without a dependency;
- whether the breakpoints follow M3 window classes;
- how the M3 springs are reproduced with `svelte/motion`, and with which numbers;
- how far "expressive" goes in the work areas (employer, campus, admin).

The full design rationale is in [`ai_docs/design/findme-expressive.md`](../design/findme-expressive.md) §A. The review corrections in its §Z take precedence over that design text. This ADR takes precedence over both, per the precedence rule in AGENTS.md §1.

## Options considered
1. **Component source:** (a) `@material/web` Lit components; (b) shadcn-svelte primitives restyled with M3 tokens; (c) primitives written from scratch. Chosen: (b). (a) is a second component system next to Bits UI, ships shadow-DOM components that Tailwind cannot style, and is in maintenance mode. (c) throws away the accessible Bits UI behaviour the app already relies on.
2. **Colour generation:** (a) `material-color-utilities` at runtime (dynamic colour from a seed or wallpaper); (b) the same algorithm run once, with the result written as static OKLCH tokens; (c) hand-picked colours. Chosen: (b). FINDME has one brand palette, so a runtime generator is a dependency that computes a constant. (c) loses the tonal relations M3 roles depend on.
3. **Shapes:** (a) a runtime port of `RoundedPolygon`; (b) the same port run at build time, with the paths committed as JSON; (c) CSS `clip-path: shape()` or `corner-shape`; (d) hand-drawn SVGs. Chosen: (b). (a) sends geometry code to every visitor in order to compute constants (§Z P1). (c) has no cross-browser support yet. (d) cannot morph, because the paths do not share a structure.
4. **Breakpoints:** (a) redefine the Tailwind breakpoints as the M3 window classes (600/840/1200/1600 px); (b) keep the Tailwind defaults and map each window class onto them. Chosen: (b). (a) would shift hundreds of existing `sm:`/`md:`/`lg:` classes, and UI-13 fixes 320/768/1024.
5. **Springs:** (a) a spring or animation library; (b) `svelte/motion` `Spring` with the M3 stiffness and damping converted by the textbook formula; (c) `svelte/motion` with presets fitted to the analytic M3 springs. Chosen: (c). (a) is a new dependency. (b) turned out over-damped in Svelte's per-frame integrator (decision 6).

## Decision
1. **Design language.** "FINDME Expressive" is M3 Expressive translated into static design tokens. They are applied through Tailwind v4 utilities and the shadcn-svelte primitives. The project does not use `@material/web`, does not run `material-color-utilities` at runtime, and adds no runtime dependency for it.
2. **Colour.** The M3 colour roles come from seed teal `#0F766E` with orange `#F97316` as tertiary, in the standard-contrast scheme (2021 spec, HCT). They are written once as static OKLCH values, named `--md-<role>`, on `:root` (light) and `.dark` (dark) in `apps/web/src/routes/layout.css`.
   - Semantic `success`, `warning` and `info` roles are added, each with `-container` and `on-` pairs.
   - The shadcn variables are mapped onto these roles (design doc §A.2), so existing primitives keep working. Two of the mappings matter most: `--accent` becomes **neutral** (surface-container-highest), and the orange moves to `tertiary`.
   - Brand orange `#F97316` (`brand-orange`) is decoration only and always carries `on-brand-orange` (`#341100`, 6.11:1). It never carries white text (2.80:1).
   - `@theme inline` exposes all roles as Tailwind colours.
   - Every text pair must reach 4.5:1 and every control boundary or icon 3:1, in light and dark. TC-UX-101 checks this by parsing `layout.css` and converting OKLCH to sRGB without a library.
   - Text never sits on a translucent or `backdrop-blur` surface (ADR-0035 counts axe *incomplete* as a failure).
3. **Token contract.** These names are the stable API for every slice. The developer reference is `apps/web/src/lib/design/tokens.md`.
   - Colour utilities: the M3 roles above, plus the legacy shadcn names (`background`, `foreground`, `card`, `muted`, `accent`, `border`, `input`, `ring`, …).
   - Shape: `rounded-shape-{none,xs,sm,md,lg,lg-plus,xl,xl-plus,2xl,full}` = 0/4/8/12/16/20/28/32/48/9999 px (`--radius-shape-*`). shadcn `--radius` = 12 px. A corner that morphs uses explicit px per size in `tv()` rather than `full` (§Z P1).
   - Type: `text-{display-hero, display-lg|md|sm, headline-lg|md|sm, title-lg|md|sm, body-lg|md|sm, label-lg|md|sm}`, each setting size, line height, tracking and weight. Plus Jakarta Sans Variable is the primary font and Inter the fallback (UI-17), loaded with `@fontsource-variable/*`. A metric-matched local fallback face keeps the font swap free of CLS.
   - Elevation: `shadow-e1..e5`. Hierarchy comes from the surface containers first, and shadows are reserved for floating elements.
   - State: `state-layer` (hover 8 %, focus and pressed 10 %, dragged 16 %). Disabled is 38 % for content and 12 % for the container.
   - Focus: `outline: 2px solid var(--ring); outline-offset: 2px` on every `:focus-visible`. `forced-colors: active` adds a system-colour outline to current and selected states.
   - Motion: `ease-{standard, standard-decel, standard-accel, emphasized, emph-decel, emph-accel, spring-fast, spring, effects}` and the durations `--dur-{short1..4, medium1..4, long1..4, spring-fast, spring-default, spring-slow, effects-fast, effects-default, effects-slow}`, used as `duration-(--dur-…)`.
   - JS: `#lib/design/motion.ts` (`springs`, `tweens`, `easings`, `durations` and reduced-motion-aware helpers) and `#lib/design/status-tone.ts`. The status tones are `neutral | primary | tertiary | info | success | warning | destructive`, each with container, solid and text classes. Every status badge in the app takes its tone from this one map. A rejected application is `neutral`, not red.
   - Class merging: `#lib/components/ui/merge.ts` (`cn`, `tv`) registers the new text, radius, shadow and ease scales with the merger. Without it, `text-label-lg` is read as a text colour.
4. **Primitives.** `components/ui/**` is still added only with the `shadcn-svelte` CLI, and its `tv()` variants may then be adapted in place (TODO §0.1 rule 7). Shared building blocks that do not come from shadcn live in `components/{patterns,state,shape,illustrations,shell}/`.
   - Button sizes are 40 px (default, M3 "S"), 56 px (`lg`, "M") and a hero `xl` that is 64 px below `lg` and 96 px from `lg` (a 96 px button does not fit a phone hero next to the headline). Pressed corners shrink with the fast spring; colour, border and shadow change on the effects curve. Below `sm` buttons are 44 px pills (22 px corners).
   - Every interactive primitive reaches 44 px below `sm` (the T7 target, WCAG 2.5.5 size, well above the 2.5.8 minimum of 24 px; TC-UX-104).
   - Existing variant and size names stay, and new ones are only added, so feature code keeps compiling.
5. **Shapes.** `apps/web/scripts/shapes/generate.ts` is a TypeScript port of androidx `graphics-shapes` (`RoundedPolygon`, `CornerRounding`, `Cubic`, `Shapes`) and the `MaterialShapes` constants.
   - It runs at build time (`pnpm shapes:gen`) and writes the committed `src/lib/design/shapes/shapes.json`. That file holds 15 curated shapes, each a closed, clockwise list of cubics in a 0..1 box (only the cubics; the runtime builds the SVG path). Each outline starts where its androidx definition starts, not at a common point; `resample()` rotates the start to the top before a morph.
   - The runtime code (`#lib/design/shapes`) only resamples two outlines to 64 equal-arc-length cubics and interpolates them for a morph. It never runs `RoundedPolygon`.
   - The port is Apache-2.0 code, not a dependency. Each ported file carries the attribution header, and the repository-root `NOTICE` names the source. TC-UX-102 fails when `shapes.json` drifts from the generator output.
   - A shape never carries meaning on its own: text, an icon or ARIA always goes with it. The focus ring sits on the wrapper, so a clip path cannot cut it off.
6. **Motion.** Spatial changes (position, size, corners, morph) use springs, and colour or opacity changes use effects curves that never overshoot. Only `transform` and `opacity` are animated, plus `border-radius` for the corner morph of buttons, toggles and chips. A meter uses `scaleX` or `stroke-dashoffset`, and those run on paint, so loaders that are off screen pause (IntersectionObserver).
   - **CSS curves.** `--ease-spring-fast` is the M3 expressive fast spatial spring (stiffness 800, ζ 0.6, 360 ms). The design doc's `linear()` curve for it matches the analytic spring to ±0.002, so it is kept. `--ease-spring` is the default/slow spatial spring at **ζ 0.8** (435/600 ms). This corrects design doc §A.6, which reused the ζ 0.6 curve for default and slow. Effects take 150/231/326 ms on the critically damped `--ease-effects`.
   - **Svelte presets, calibrated.** Svelte's `Spring` integrates once per frame (`d = v + (k·Δ − c·v)` at 60 fps). With the textbook conversion (`k = stiffness/3600`, `c = 2ζ√stiffness/60`, the values first proposed in §A.6), the springs are over-damped: the fast spring peaks at 1.040 instead of 1.095. Each preset was therefore fitted by grid search (step 0.001) to the analytic M3 spring over its token duration at 60 fps. TC-UX-103 keeps every spatial preset within RMS 0.03 of its CSS curve.

     | Preset | M3 spring | Duration | Textbook k / c → peak, RMS | **Calibrated k / c** → peak, RMS |
     |---|---|---|---|---|
     | `fastSpatial` | 800, ζ 0.6 (peak 1.095) | 360 ms | 0.222 / 0.566 → 1.040, 0.076 | **0.136 / 0.393** → 1.099, 0.017 |
     | `defaultSpatial` | 380, ζ 0.8 (peak 1.015) | 435 ms | 0.106 / 0.520 → 1.000, 0.050 | **0.068 / 0.361** → 1.023, 0.010 |
     | `slowSpatial` | 200, ζ 0.8 (peak 1.015) | 600 ms | 0.056 / 0.377 → 1.002, 0.037 | **0.040 / 0.287** → 1.021, 0.007 |
     | `standard` | 700, ζ 0.9 (peak 1.002) | 317 ms | 0.194 / 0.794 → 0.997, 0.064 | **0.104 / 0.468** → 1.008, 0.010 |

   - **Frame-rate caveat.** Svelte's step does not adjust to the frame rate. At 120 Hz the calibrated presets lose most of the bounce (fast spatial peak 1.007, at 144 Hz 1.000). The motion stays correct, it is only less expressive. Shape and bounds changes that must bounce the same on every screen use CSS transitions. The Svelte springs are for values driven from JS, such as morph progress and drag. Effects always use `Tween`, never a spring. There is no CSS `--ease-spring-standard`; the standard spring exists only in JS.
   - **Reduced motion.** With `prefers-reduced-motion: reduce`, every spatial motion (travel, scale, overshoot, morph, loader rotation, confetti) becomes an effects fade of at most 200 ms, and stagger is off. In CSS, every `--dur-*` is capped at 200 ms and the spring and emphasized curves point at `--ease-effects`. In JS, `springOptions` lands on the target value on the first frame, `tweenOptions` caps at 200 ms, and `motionParams` removes travel and delay. Loaders switch to an opacity pulse.
   - **Loops.** No decorative loop runs longer than 5 s without a control (WCAG 2.2.2).
   - **Page transitions** (UI-19, U2) use same-document View Transitions. None runs on the first load, none waits for data inside the callback, each takes at most 250 ms and is skipped on input, and a page names at most 3 elements. The mechanics belong to ADR-0037 and TDD §7.8.
7. **Breakpoints.** The Tailwind defaults stay. The M3 window classes map onto them as follows (design doc §B.1):

   | M3 window class | Range | Tailwind | Navigation |
   |---|---|---|---|
   | Compact | < 768 px (from 320 px) | default, `sm` | top app bar + bottom bar |
   | Medium | 768–1023 px | `md` | collapsed rail |
   | Expanded | 1024–1279 px | `lg` | expanded rail, 2 panes |
   | Large | ≥ 1280 px | `xl` | expanded rail, list-detail or supporting pane |

   The rail, bar and pane behaviour is decided in ADR-0037 (U2).
8. **Expressive areas and work areas.** The public, seeker and auth areas are *expressive*: display type, library shapes, spatial springs and illustrations. The employer, campus and admin areas are work areas: the *standard* motion scheme, compact density and no decorative shapes beyond loaders and status markers. Both kinds of area use the same tokens. Every viewport has one filled CTA, and outside loaders it shows at most two expressive shapes (five in the landing hero mosaic).
9. **Honest gamification (principle).** Progress and achievement are derived only from server data, such as `profile_completeness`, applications and earned badges. The app has no daily streaks, no leaderboards, no fake urgency and no statistic without a source, and every gamified element can be dismissed. The rules, data sources, celebration moments and reduced-motion behaviour are decided in ADR-0038 (U4).
10. **Out of scope.** The medium and high contrast schemes (`prefers-contrast: more`) are a follow-up. `corner-shape: squircle` is allowed only as progressive enhancement under `@supports`, and `clip-path: shape()` is not used.

## Consequences
- Positive:
  - One token contract covers every slice (U1–U7), and contrast is tested instead of assumed.
  - Status colours come from one map.
  - The focus indicator is solid and has enough contrast.
  - Touch targets on phones reach 44 px (WCAG 2.5.5 size).
  - No runtime dependency is added. The shape geometry costs only a JSON file of about 7.7 KB gz plus the interpolation code.
  - Existing primitives keep their API, because the shadcn variables are mapped rather than renamed.
- Negative / costs:
  - The new button heights (32 → 40 px default, 44 px targets on compact), the radius scale and the card border shift the layout on every page. Brittle `.nth()` selectors and tab-stop counts may move.
  - Changing `--accent` to neutral turns every former orange `accent` use grey until it moves to `brand-orange` or `tertiary`.
  - Spring bounce depends on the frame rate.
  - The palette is fixed, so a rebrand means recomputing the roles offline and re-running TC-UX-101.
  - The CSS grows. The budget is ≤ +15 KB gz against the U1 baseline.
- Follow-ups:
  - The AppShell and navigation (ADR-0037, U2) and the gamification rules (ADR-0038, U4) are separate decisions.
  - The `prefers-contrast: more` schemes.
  - Design doc §A.6 is superseded by decision 6 (preset values and the ζ 0.8 `--ease-spring`).

## Alternatives considered
| Option | Why not chosen |
|---|---|
| `@material/web` components | Second component system beside Bits UI, Lit and shadow DOM that Tailwind cannot style, in maintenance mode |
| `material-color-utilities` at runtime (dynamic colour) | A dependency that computes a constant: FINDME has one brand palette |
| Keep the shadcn default theme and only recolour it | Leaves the audit's gaps open: no semantic roles, no shape, type or motion scale |
| Tailwind breakpoints redefined as M3 window classes (600/840/1200) | Shifts hundreds of existing responsive classes; UI-13 fixes 320/768/1024 |
| Runtime `RoundedPolygon` port | Ships geometry code to every visitor to compute constants |
| CSS `clip-path: shape()` / `corner-shape` as the shape mechanism | Not supported across browsers; SVG `clipPath` works everywhere |
| A spring/animation library (Motion, Popmotion) | New dependency category; `svelte/motion` covers it once calibrated |
| Textbook stiffness/damping conversion for `Spring` | Over-damped in Svelte's integrator (fast spatial peaks at 1.040, not 1.095) |
| Streaks, leaderboards and countdowns for engagement | Dishonest pressure on job seekers; contradicts the "honest progress" principle |

## Amendment U7 (2026-11-27): bundle budget of the U series
**Status:** Accepted (owner decision 2026-11-27). The limits below are locked: no later slice raises them again.

**Context.** The series budget was CSS ≤ +15 KB gz and JS ≤ +20 KB gz against the pre-U baseline (`ai_docs/design/baseline.md`: CSS 23.2 KB, JS 773.7 KB). The redesign added the shared components (`patterns`, `state`, `shell`), the shape library and its interpolation, the motion helpers and the new seeker, employer, campus and admin screens of U3–U6, which load per route. After U6 the whole app measured JS 909.2 KB gz (+135.5 KB) and CSS 33.5 KB gz (+10.3 KB), so the JS budget of +20 KB could not hold without dropping delivered features. What a visitor pays before the first paint is tracked separately: the script a page loads before its LCP (Lighthouse transfer size per page) is recorded per slice in `baseline.md`, and the Lighthouse gate (no page more than 10 % worse than the pre-U baseline) stays as it is.

**Decision.**
- Whole-app JS gz ≤ baseline + 130 KB, that is **≤ 903.7 KB**.
- Whole-app CSS gz ≤ baseline + 15 KB, that is **≤ 38.2 KB**.
- Measured as in `baseline.md`: `pnpm build` of `apps/web`, then the gzip (zlib default level) of every `.js` and `.css` file under `build/_app`, summed per type, in KB of 1 024 bytes.
- `TC-UX-704` (`apps/web/scripts/bundle-budget.test.mjs`, part of `pnpm test` of `@findme/web`) builds the app and asserts both limits.
- U7 trims JS by at least 5.5 KB gz (909.2 → ≤ 903.7 KB) without dropping a feature: dead code, duplicate components (for example `AdminPager` beside `patterns/Pager`), unused shape data, duplicated helpers and large static tables.

**Consequences.** A slice that adds JS must pay for it inside the limit. The per-page script before LCP and the Lighthouse gate remain the user-facing performance checks; the whole-app limit only stops the total from drifting.
