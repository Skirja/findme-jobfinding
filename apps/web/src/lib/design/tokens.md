# FINDME Expressive tokens (developer reference)

Source of truth: `src/routes/layout.css` (CSS) and `#lib/design/motion.ts`, `#lib/design/status-tone.ts`
(JS). The design rationale is in `ai_docs/design/findme-expressive.md` §A. Tests: TC-UX-101 (`contrast.test.ts`,
`tokens.test.ts`, `status-tone.test.ts`) and TC-UX-103 (`motion.test.ts`).

## Colour

Roles are static OKLCH values on `:root` (light) and `.dark` (dark), named `--md-<role>`. Use them through Tailwind:

| Use                | Classes                                                                                                                                                                  |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Page, cards, menus | `bg-background` (= surface), `bg-card` (lowest; dark: low), `bg-popover` (container)                                                                                     |
| Surface hierarchy  | `bg-surface`, `bg-surface-dim`, `bg-surface-bright`, `bg-surface-container-{lowest,low,,high,highest}`                                                                   |
| Text               | `text-on-surface` (= `text-foreground`), `text-on-surface-variant` (= `text-muted-foreground`)                                                                           |
| Filled CTA         | `bg-primary text-primary-foreground`                                                                                                                                     |
| Tonal              | `bg-secondary text-secondary-foreground` (= secondary-container), `bg-primary-container text-on-primary-container`, `bg-secondary-container text-on-secondary-container` |
| Orange accent      | `bg-tertiary text-on-tertiary`, `bg-tertiary-container text-on-tertiary-container`                                                                                       |
| Brand orange       | `bg-brand-orange text-on-brand-orange` only (never white text: 2.80:1)                                                                                                   |
| Status             | `{bg,text}-{success,warning,info}`, `on-*`, `*-container`, `on-*-container`; error = `destructive`, `destructive-foreground`, `error-container`, `on-error-container`    |
| Lines              | `border-border` (= outline-variant, decorative), `border-input` / `border-outline` (controls, ≥3:1), `ring` (= primary)                                                  |
| Inverse            | `bg-inverse-surface text-inverse-on-surface` (snackbar), `text-inverse-primary`                                                                                          |

`--accent` is now **neutral** (surface-container-highest) for hovered menu items and ghost buttons. Anything that used
`accent` as the brand orange moves to `brand-orange` (decoration) or `tertiary` (text/fill).

Mapping choices where the design doc and the task brief differed: `--popover` = surface-container (M3 menu) and `--card`
= surface-container-lowest in light and surface-container-low in dark (doc §A.2 followed; outlined cards use `bg-card`, so
they sit one tone above the dark page). `--sidebar` = surface-container-low rather than the doc's original `surface`, so
the rail separates from the page without a line (doc §A.2 updated), with `--sidebar-accent` = secondary-container.

Never put text on translucent or `backdrop-blur` surfaces (axe reports _incomplete_, ADR-0035 counts it as failed).

## Status tones

`#lib/design/status-tone.ts`: `statusTone(domain, status)` returns `neutral | primary | tertiary | info | success |
warning | destructive`; `toneContainerClass[tone]` (badges, chips), `toneSolidClass[tone]` (dots, counters) and
`toneTextClass[tone]` (icons/text on the page or a card). Every pair is contrast-checked in light and dark.
`tertiary` is included for "Sponsor" (tertiary-container); "Unggulan" uses `primary`. A rejected application is
`neutral`, not red (§A.3). `<Badge variant={statusTone(domain, status)}>` takes every tone; its tone variants are
built from `toneContainerClass`, so there is one source.

## Primitive sizes

- Button: `default` 40px, `sm` 32px, `lg` 56px, `xl` 64px (96px from `lg`, hero only). Below `sm` every size is at least a
  44px pill (`rounded-[22px]`); the press morph still applies there.
- Icon button: `icon` 40px and `icon-sm` 32px with a 48px hit area (`::after`); `icon-chip` is the 24px remove "X" of a
  chip with a 44px hit area at every width.
- Filter chip: `<Toggle size="chip">` (32px, 8px corner, 16px + `secondary-container` when pressed, 48px hit area).
- Transitions: the corner morph uses `--ease-spring-fast`, colour/border/shadow use `--ease-effects` (never overshoot).
- `html` has `scroll-padding-top: calc(var(--header-h) + 1rem)` and a bottom padding for the bottom bar, so
  `focusAndReveal()` and `#anchor` targets never land under the sticky header.

## Shape

`rounded-shape-{none,xs,sm,md,lg,lg-plus,xl,xl-plus,2xl,full}` = 0/4/8/12/16/20/28/32/48/9999px, with the side variants
(`rounded-t-shape-xl` for a bottom sheet). shadcn `--radius` = 12px (`rounded-lg`). For a corner morph use explicit px per
size in `tv()` rather than `full`, with `border-radius` on `--ease-spring-fast`/`--dur-spring-fast` and colours on
`--ease-effects` (see `button.svelte`).

## Type

`text-{display-hero,display-lg,display-md,display-sm,headline-lg,headline-md,headline-sm,title-lg,title-md,title-sm,
body-lg,body-md,body-sm,label-lg,label-md,label-sm}` set size, line height, tracking and weight together (§A.4). Add
`text-balance` to display/headline. Numbers in KPIs, money and timers: `tabular-nums` (Plus Jakarta Sans ships `tnum`, verified
in its GSUB table; it has no `lnum`). Font weight is never animated (ADR-0036 decision 6: only `transform`, `opacity` and
the corner `border-radius`).

### Font fallback

`'Plus Jakarta Sans Fallback'` is `local(Arial | ArialMT | Liberation Sans | Arimo)` with `size-adjust: 104.67%`,
`ascent-override: 99.17%`, `descent-override: 21.21%`, `line-gap-override: 0%`. Derived from the latin woff2 (wght 400,
UPM 1000, hhea ascender 1038 / descender −222 / gap 0) against Arial's advance widths, weighted on an id + en UI sentence
(Segoe UI would need 105.74%, so Arial is the closer and more portable fallback). The fallback face carries the
union of the Plus Jakarta Sans subset ranges as its `unicode-range`, so Inter, next in the stack, serves every other
script. Preloading the latin woff2 is part of the app shell (U2), not this file.

## Elevation, state layer, focus

- `shadow-e1..e5`: key 0.3 + ambient 0.15. Hierarchy comes from surface-container first; shadows only for floating
  elements (menu/popover e2, FAB e3 → e4 on hover, dialog e3, bottom bar e2).
- `state-layer`: a `currentColor` overlay under the content (hover 8% on hover-capable pointers, focus 10%, pressed 10%
  incl. `[data-pressed]`, `[data-dragging]` 16%, none when `:disabled`, `[data-disabled]` or `[aria-disabled=true]`). It
  sets `position: relative` unless the element is `absolute`, `fixed` or `sticky`, and `isolation: isolate`.
- Focus: every `:focus-visible` gets `outline: 2px solid var(--ring); outline-offset: 2px` (base layer). Components that
  add `outline-none` + `ring-ring/50` override it; the primitives must drop that pair to get the solid ring.
- `forced-colors: active`: `[aria-current]`, `[aria-selected=true]`, `[data-state=checked]`, toggles and chips
  (`[data-state=on]`, `[aria-pressed=true]`, `[aria-checked=true]`) and active tabs get a `CanvasText` outline because
  fills and the state layer disappear.
- `--header-h` and `--bottom-bar-h` default to 64px until the shell measures them.

## Motion

CSS (`@theme static`, so the variables always exist):

| Token                                 | Value                                                                                                     |
| ------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `ease-standard` / `-decel` / `-accel` | `cubic-bezier(.2,0,0,1)` / `(0,0,0,1)` / `(.3,0,1,1)`                                                     |
| `ease-emphasized`                     | `linear()` M3 emphasized path                                                                             |
| `ease-emph-decel` / `-accel`          | `cubic-bezier(.05,.7,.1,1)` / `(.3,0,.8,.15)`                                                             |
| `ease-spring-fast`                    | M3 expressive fast spatial (stiffness 800, ζ 0.6), with `--dur-spring-fast` 360ms                         |
| `ease-spring`                         | M3 expressive default/slow spatial (ζ 0.8), with `--dur-spring-default` 435ms / `--dur-spring-slow` 600ms |
| `ease-effects`                        | effects (critically damped), with `--dur-effects-{fast,default,slow}` 150/231/326ms                       |

Durations: `duration-(--dur-short1..4)` 50–200ms, `--dur-medium1..4` 250–400ms, `--dur-long1..4` 450–600ms.

JS (`#lib/design/motion.ts`): `springs.{fastSpatial,defaultSpatial,slowSpatial,standard}` for `new Spring(v, …)`,
`tweens.{effectsFast,effectsDefault,effectsSlow}` for `new Tween(v, …)`, `easings.*` (JS twins of every `ease-*`),
`durations.*`, and the reduced-motion-aware helpers `springOptions(name)`, `tweenOptions(name)`, `motionParams(params)`
(for `fly`/`scale`/`fade`) and `isReducedMotion()`. Colour and opacity always use a tween, never a spring.

### Reduced motion

`prefers-reduced-motion: reduce` caps every `--dur-*` at 200ms and points `--ease-spring-fast`, `--ease-spring`,
`--ease-emphasized`, `--ease-emph-decel` and `--ease-emph-accel` at `--ease-effects` (no overshoot). In JS `springOptions` returns `{stiffness: 1, damping: 1}` (the value
lands on the first frame; `spring.set(v, { instant: true })` is equivalent), `tweenOptions` caps at 200ms with the effects
easing, and `motionParams` removes `x`/`y`/`start` and `delay` and caps `duration` at 200ms. Components still choose fade
over travel (`motion-safe:` / `motion-reduce:`), and loaders switch to an opacity pulse.

### Spring calibration (input for ADR-0036)

Svelte's `Spring` integrates per frame (`d = v + (k·Δ − c·v)` at 60 fps), so the textbook conversion of the M3 springs
(`k = stiffness/3600`, `c = 2ζ√stiffness/60`, the values first proposed in §A.6) is over-damped: the fast spring peaks at
1.040 instead of 1.095. Each preset was fitted (grid search, step 0.001) to the analytic M3 spring over its token duration
at 60 fps; TC-UX-103 keeps every spatial preset within RMS 0.03 of its CSS `linear()` curve.

| Preset           | M3 spring               | Duration | Textbook k / c → peak, RMS    | Calibrated k / c → peak, RMS      | Error at end |
| ---------------- | ----------------------- | -------- | ----------------------------- | --------------------------------- | ------------ |
| `fastSpatial`    | 800, ζ 0.6 (peak 1.095) | 360ms    | 0.222 / 0.566 → 1.040, 0.0764 | **0.136 / 0.393** → 1.099, 0.0167 | 0.0037       |
| `defaultSpatial` | 380, ζ 0.8 (peak 1.015) | 435ms    | 0.106 / 0.520 → 1.000, 0.0504 | **0.068 / 0.361** → 1.023, 0.0095 | 0.0025       |
| `slowSpatial`    | 200, ζ 0.8 (peak 1.015) | 600ms    | 0.056 / 0.377 → 1.002, 0.0373 | **0.040 / 0.287** → 1.021, 0.0073 | 0.0019       |
| `standard`       | 700, ζ 0.9 (peak 1.002) | 317ms    | 0.194 / 0.794 → 0.997, 0.0639 | **0.104 / 0.468** → 1.008, 0.0103 | 0.0039       |

Findings:

- The §A.6 fast `linear()` curve matches the analytic 800/ζ 0.6 spring to ±0.002, so it is kept as `--ease-spring-fast`.
- §A.6 reused that curve for default/slow, but M3 default and slow spatial springs are ζ 0.8 (1.5% overshoot, not 9.4%).
  `--ease-spring` is therefore the analytic ζ 0.8 curve; it is the same normalised curve for 380/435ms and 200/600ms.
- Svelte's step is not frame-rate independent: at 120 Hz the calibrated presets lose most of the bounce (fast spatial
  peak 1.007, RMS 0.056 vs the curve; 144 Hz: 1.000, 0.064). The motion stays correct, only less expressive; CSS
  `linear()` transitions are unaffected. Prefer CSS transitions for shape/bounds changes that must bounce identically
  everywhere, and the Svelte springs for values driven from JS (morph progress, drag).
