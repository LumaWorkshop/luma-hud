# `slim.core` changelog

Each version of the view's mockup, newest first: what changed and why.
Dates are when the version was written; a status change gets its own line.

## Deprecated, 2026-12-18

- Deprecated by the maintainer: v0.3 still builds it, and the segment
  groups and presets replace it in v0.4 (ADR-0020). To retire after.

## v5, 2026-12-17, for v0.2

- 2026-12-18, a wording change, no new version: `style.reach` is set with
  `luma-hud set` from v0.3; `LUMA_HUD_STYLE_REACH` is retired (S4).
- 2026-12-18, a wording change, no new version: thresholds that say
  act now take the style class `critical`, not `error`, and
  `five_hour.pace.red_margin` is `five_hour.pace.critical_margin`. What is
  shown is unchanged.
- Accepted by the maintainer: the version v0.2 implements.
- Proposed: branch joins `slim.core`, last, in a segment group of its own,
  for v0.2. The name with `*` for uncommitted changes, cut by the middle
  to 29 columns, never through the first Jira-style key, as agreed in the
  research. `*` kept after checking it is a convention most developers
  know, from VS Code's status bar and Git's own prompt.
- Branch fits the room the terminal leaves, from `COLUMNS` minus four, up
  to 50 columns: agreed with the maintainer, in place of a fixed cap of 29.
  80 columns was an agent's assumption, never stated; and Claude Code cuts
  an overlong line at its end, which would lose the part of a branch the
  middle cut keeps. So Luma HUD cuts first.
- Agreed with the maintainer: a detached HEAD shown as its tag or short
  commit, then `(detached)`, dropped first when short; `?` when `git
  status` misses the deadline, rather than no mark, which would claim a
  clean tree; and hiding below 8 columns of room.
- v4 as accepted: `git show 944527d:docs/design/views/slim.core/mockup.md`.

## v4, 2026-12-17, released in v0.1.4

- Accepted by the maintainer, to ship as v0.1.4.
- Proposed: yellow for context comes where the model family's measured
  quality has fallen by a tenth: 128K tokens for Opus, 32K for Sonnet;
  Haiku, Fable and any other family take the Opus number. Replaces 120K
  tokens or half the window, which was a judgment between older studies,
  and the half-window cap, a design choice with no data behind it. On a
  1M auto-compact window, 120K read as about 12%, and the yellow felt too
  early to be useful; the Claude 5 evidence puts the drop at 128K for
  Opus, so on 1M it is still early, at 13%, and that is the data. Chosen
  by the maintainer over a 5% drop (earlier), the coding scores (later,
  weaker evidence) and one number for every model (late for Sonnet), to
  try and see. Red is unchanged.
- Two variants added: *Sonnet, past its best sooner* and *On a 1M
  auto-compact window*.
- v3 as accepted: `git show b8ce2eb:docs/design/views/slim.core/mockup.md`.

## v3, 2026-12-17, released in v0.1.2

- Known issue, 2026-12-17: cost still shows for a subscriber at times,
  even mid-session with context known, so Claude Code sent neither usage
  window in that update. The cause is not confirmed: an update drawn while
  a background agent runs, a five-hour reset with no seven-day window
  sent, or something else. Every rule without memory leaves a hole, so the
  fix is the per-session memory planned for v0.5: once a session has shown
  a usage window, it is a subscription, and cost never shows for it again.
  Kept for v0.5 by the maintainer, rather than fixed out of order. The
  same memory closes the resumed-session gap noted under v2, and the
  moments after `/clear` or `/compact`.
- Accepted by the maintainer, to ship as v0.1.2.
- Corrected on acceptance: the *Before the first response* variant showed
  `| 5h 37%`, but Claude Code sends no usage windows before the first
  response, so the line is `Opus 4.5 (high) ░░░░░░░░ --%`. The five-hour
  window's own jump is open question 8.

- Proposed: context never hides. When the harness has not reported context
  used, before the first response and after `/clear` or `/compact`, the
  segment shows an empty gauge and `--%`, both dim, instead of hiding. A
  segment that jumps into place on the first response is jarring, and
  context is read all session, so the gauge and percent are always on the
  line. Agreed with the maintainer. Chosen over showing 0%, which
  would be false since context is never empty, over the last value read,
  wrong after `/clear`, and over a gauge with no percent, which reads as
  0%. `--%` over `-%`, `??%`, `?` and `…`: it reads as "no reading yet"
  and is as wide as a two-digit percent.
- v2 as accepted: `git show 7edbd0f:docs/design/views/slim.core/mockup.md`.

## v2, 2026-12-17, fixed in v0.1.1

- Fixed: cost flashed for a subscriber at the moment the five-hour window
  reset, when the harness briefly sends no five-hour window. Any usage
  window, seven-day included, now marks a subscription, and $0.00 shows
  nothing. Still open: a resumed session with a cost, before its first
  response, can flash it; closing that needs memory between updates (v0.5).


- Accepted by the maintainer: the version v0.1 implements.
- Color moves from the gauge to the value: the percent takes the
  style class, and the gauge and the `5h` label stay plain, by default.
  The maintainer found the percent least distracting, and wants to try the
  whole segment over time.
- A setting, `style.reach`: `value`, the default, or `segment`, which
  colors the whole segment. `LUMA_HUD_STYLE_REACH` sets it until settings
  files arrive in v0.3.
- `warn` is amber, `rgb(245, 195, 68)`, matching Claude Code's own "auto
  mode on", instead of the terminal's yellow.

## v1, 2026-12-17

- As accepted: `git show b19ef16:docs/design/views/slim.core/mockup-v1.md`.

- Accepted by the maintainer: the version v0.1 implements. Stateful
  five-hour pace is wanted later, in v0.5.

- First version: phase 0's first candidate, candidate B of research-hud.md
  without branch or cost. Model and context share a segment group; the
  five-hour window follows the separator.
- Rewritten, still a draft, in the agreed mockup shape: a
  standard look, variants with prose, the logic once. Goals, problems and
  nevers added to the README.
- Cost added, still a draft: on API-key accounts it takes the five-hour
  window's place, by the maintainer's call.
