# MVP roadmap

The plan for Luma HUD on Claude Code, to the MVP through the first release.
**This is the live document.** Every phase below is a draft awaiting the
maintainer's review.

Terms are the [glossary](../glossary.md)'s. What Luma HUD must achieve is in
the [requirements](../requirements.md); why, in the
[design principles](design-principles.md). The evidence
behind each choice is in [prior-art.md](prior-art.md), the
[data catalog](agent-session-data-catalog.md) and
[programming-language-selection.md](programming-language-selection.md).

## The goal

Point Claude Code's status line at Luma HUD once. From then on, one line tells
you what you need to know about the session, in time for every update, and
when you want more you can expand it and collapse it again. It is good enough to
use every day from the first release, and better than a minimal hand-written
status line in every way the requirements name.

## How we work

Each phase runs the same way:

1. **Agree first.** Before any code, the maintainer and the agent agree the
   phase's decisions, listed under the phase. Each decision is written as a
   record in [docs/decisions](../decisions/README.md) and linked from its
   phase. Terms the phase needs go in the glossary first.
2. **Build in pieces.** Each piece is one branch, small enough for hours, not
   days, and merged only once its check passes.
3. **Prove the phase.** The phase's proof is run against real sessions, and
   the result is recorded here before the next phase starts.

A phase that shows an earlier decision was wrong changes the decision here
first, then the code. A phase that shows a requirement was wrong changes the
requirement first.

## Principles

- **Render what the harness gives** (ADR-0004). Native values are facts; Luma
  HUD shows the harness's figure wherever it has one and never recomputes a
  percentage the harness reports (R16).
- **A slim view of one line** (ADR-0003), two at most. Full views only when a person asks (R22).
- **Every collection is bounded.** A deadline, a cache, and a segment that
  hides itself rather than holding up the line (R8).
- **Always a line.** Whatever the input, the renderer prints something and
  exits 0 (R9).
- **A few good choices.** A segment is on or off; a metric has a threshold
  table. Nothing else in the first release (R19).
- **Formative over informative.** A segment in `slim.core` names the
  decision it informs (R25). A hint is worth more than a color.
- **Measure, then set the budget.** R7's 50 ms is a placeholder until phase 2
  measures real renders.

## Decided so far

As decision records in [docs/decisions](../decisions/README.md). Each record's
stage is in its own front matter, and nowhere else:

- [ADR-0001](../decisions/ADR-0001-write-luma-in-go.md) Write Luma HUD in Go
- [ADR-0002](../decisions/ADR-0002-render-in-a-short-lived-process.md) Render in a short-lived process, with no background service
- [ADR-0003](../decisions/archived/ADR-0003-one-line-by-default.md) A slim view of one line, with full views on request
- [ADR-0004](../decisions/ADR-0004-render-what-the-harness-gives.md) Render what the harness gives before reading anything else
- [ADR-0005](../decisions/ADR-0005-the-command-is-luma-hud-with-hud-as-the-name-to-type.md) The command is `luma-hud`, with `hud` as the name to type
- [ADR-0006](../decisions/ADR-0006-design-the-command-line-against-clig-dev.md) Design the command line against clig.dev, with the house policies copied in
- [ADR-0007](../decisions/ADR-0007-write-go-to-the-ranked-guides.md) Write Go to the ranked guides, checked by `scripts/check`
- [ADR-0008](../decisions/ADR-0008-where-configuration-lives.md) Configuration lives in `.luma/config` and under `~/.config/luma/luma-hud`, following XDG
- [ADR-0009](../decisions/ADR-0009-package-layout.md) Package layout, with each harness behind its own package
- [ADR-0011](../decisions/archived/ADR-0011-mock-up-every-view-before-implementing-it.md) Mock up every view before implementing it
- [ADR-0012](../decisions/ADR-0012-stay-on-v0-until-stable.md) Stay on v0.x until stable, MVP included
- [ADR-0013](../decisions/archived/ADR-0013-the-segment-contract.md) The segment contract: data in, segment parts out
- [ADR-0014](../decisions/archived/ADR-0014-views-and-view-layouts.md) A view is data: a view layout of segment groups, remembered per session
- [ADR-0015](../decisions/ADR-0015-the-collection-contract.md) The renderer collects before it renders, under one deadline
- [ADR-0016](../decisions/archived/ADR-0016-the-command-line.md) The command line: its commands, by release, built on Cobra
- [ADR-0017](../decisions/ADR-0017-show-what-matters-in-the-lines-a-person-prefers.md) Show what matters, in the lines a person prefers
- [ADR-0018](../decisions/ADR-0018-views-are-saved-settings-and-segment-groups-lay-out-the-composite.md) Views are saved settings, and segment groups lay out the composite
- [ADR-0019](../decisions/ADR-0019-the-segment-contract-data-in-styled-text-out.md) The segment contract: data in, styled text out
- [ADR-0020](../decisions/ADR-0020-mock-up-every-preset-and-segment-group-before-building-it.md) Mock up every preset and segment group before building it
- [ADR-0021](../decisions/ADR-0021-the-command-line-and-the-skill-that-drives-it.md) The command line, and the skill that drives it

## Where we are

*Updated 2026-12-18: v0.3.0 is released.* If this date is far behind the latest commit, this section
is stale: check the release plan's *Last checked* and the commit log before
trusting it.

**v0.3.0 is released**
([release](https://github.com/LumaWorkshop/luma-hud/releases/tag/v0.3.0)):
settings, with `set`, `unset` and `settings`, and `slim.minimal`, on top of
branch in `slim.core` v5, installed with one line, no Go needed
([setup.md](../setup.md)). Releases follow
[release-plan.md](release-plan.md): each adds one thing, and everything
stays v0.x well past the MVP (ADR-0012). The phases below are the work
inside those releases; where a phase's own release wording disagrees, the
release plan wins.

| Release | Added |
|---|---|
| v0.1.0 | `slim.core`: model and effort, the context gauge, the five-hour window or cost; `render`, `install`, `uninstall`, `doctor` |
| v0.1.1 | Cost no longer flashes for subscribers when the five-hour window resets |
| v0.1.2 | `slim.core` v3: context never hides, a dim empty gauge and `--%` until reported |
| v0.1.3 | Attested release binaries and the one-line installer |
| v0.1.4 | `slim.core` v4: context turns yellow by model family, on trial |
| v0.1.5 | `luma-hud debug`, and `state.json` |
| v0.2.0 | `slim.core` v5: branch, with `*` or `?`, fitted to the terminal |
| v0.2.1 | Claude through Bedrock, Vertex or a gateway shows its version and the right context color |
| v0.3.0 | Settings in `config.toml`, with `set`, `unset` and `settings`; `slim.minimal`; a model table in code |

| What v0.3 has | Where |
|---|---|
| `luma-hud render`: the slim view `slim.default` names, from the harness snapshot, Git and `config.toml`, a few milliseconds a render | `internal/`, `cmd/luma-hud/render.go` |
| Git read under a 40 ms deadline, no cache, never the network or the index lock | `internal/collect/git.go`, ADR-0015 |
| A part fitted to the room the terminal leaves, from `COLUMNS` (R2) | `internal/render/render.go`, ADR-0013 |
| The accepted mockups: `slim.core` v5, color on the value in amber, an eight-cell gauge, context colors by model, stateless five-hour pace, branch; `slim.minimal` v1, the five-hour window only when warn or critical | [views/slim.core](views/slim.core/mockup.md), [views/slim.minimal](views/slim.minimal/mockup.md) |
| `install`, `uninstall`: a `$HOME`-relative command with a not-installed fallback; `--replace`, `--project`, `--local`; `state.json` to restore | `cmd/luma-hud/setup.go`, `state.go` |
| `doctor`, in the Luma family's shape | `cmd/luma-hud/doctor.go` |
| `debug on`, `off`, `status`: logs every update while on, expiring; a log under `log.max_size` | `cmd/luma-hud/debug.go`, `log.go` |
| Settings: 15 keys, each with a default, a check and a description; read from `config.toml` over the defaults on every render; a bad file never costs the line | `internal/config/`, [research-settings.md](research-settings.md) |
| `settings`, `set`, `unset`: `set` changes only its key's line; `doctor` reports what is wrong in the file | `cmd/luma-hud/settings.go`, `doctor.go` |
| A model table in code, looked up by the model's id normalized, longest prefix first; overrides as `[models.<name>]` | `internal/config/models.go`, S11 |
| The model read the same through Bedrock, Vertex or a gateway: the id normalized first (v0.2.1) | `internal/harness/claudecode/claudecode.go`, [research-settings.md](research-settings.md), S11 |
| A test for every mockup variant, at several widths, and for Git in real repositories | `scripts/check`, run by CI on every pull request and push to `main` |
| Releases built, attested and install-checked on five platforms | `.github/workflows/`, [research-ci.md](research-ci.md) |

**Records:** listed under *Decided so far*; each record's front matter
says its stage. ADR-0010 was withdrawn unreviewed. The four written before
code: the segment contract (ADR-0013), views and view layouts (ADR-0014),
collection (ADR-0015), the command line on Cobra (ADR-0016).

**Next, in order:**

1. **An audit for old terms and concepts,** before v0.4's code: every document
   and all code, for slim and full views, segment parts, part paths,
   threshold tables, *item*, and `slim.core` as a view. Each is cleaned up or
   marked as history; research and archived records keep their history on
   purpose.
2. **v0.4: the new model,** from
   [mvp-pivot-proposal.md](mvp-pivot-proposal.md) and ADR-0017 to ADR-0021,
   its segment groups and presets mocked up first (ADR-0020). Old setting
   keys from v0.3 are translated once.

Then v0.5 to v0.8, in [release-plan.md](release-plan.md). The phases below
predate the pivot and are to be rewritten for these releases.

**Before the MVP release: retire `docs/design/views/`.** Until then it stays
as it is, and much of it is copied into the new `segment-groups/` mockups
(ADR-0020); retiring it means archiving `slim.core` and `slim.minimal` once
the presets and segment groups cover them. Agreed with the maintainer on
2026-12-18.

**The audit's approach,** agreed the same day: research documents keep
their dead ends untouched, but every reference to the roadmap, or to how
something will be built, is brought up to the new model, so an old plan never
reads as the current one and old design does not bleed into code; the current
documents get their wording fixed; the catalog's slim and full ratings
collapse into one column; the phases above are rewritten; code, `README.md`
and `setup.md` are fixed as part of v0.4, since they describe the released
product, which still has slim views until then.

**Done since v0.1, and where it is recorded:** the installer and its
front doors ([research-installer.md](research-installer.md); Homebrew and
immutable releases moved to *After the MVP*), release integrity
([research-checksums.md](research-checksums.md)), CI and the release check
([research-ci.md](research-ci.md)), debug mode
([research-cli.md](research-cli.md), *Debugging*).

**Alongside, when there is room:** the phase 0 gaps (fixtures
captured from real sessions and scrubbed, the output-patterns message
shape check); and the housekeeping below.

**The maintainer's, on their own timing:** reviewing the records. Do not
prompt for it.

**To revisit.** Choices made on today's best evidence, each to be
challenged when its trigger comes. Whoever revisits one records the outcome
where the research lives.

| Choice | Revisit when | Research |
|---|---|---|
| Context colors: yellow where the model family's measured quality falls by a tenth, Opus 128K and Sonnet 32K (v4); red within 40K tokens or 10% of compaction | Context Arena or another source publishes per-length results for the 5.5 models; a new model generation ships; Claude Code changes `used_percentage` or auto-compact; or yellow still feels wrong in use. Being tried for a few days from 2026-12-17: does yellow prompt a reset? The maintainer expects to revisit how yellow and red work; models nobody knows, model names and one normalizer for every harness are gathered for then. | [views/slim.core/research.md](views/slim.core/research.md), *What context used is for* and *For the revisit: models, names and the unknown* |
| Color reaching the value only (`style.reach = value`), and amber for `warn` | After trying both reaches over time; on a light background | [views/slim.core](views/slim.core/mockup.md) |
| The gauge: eight cells, shade on shade | When it reads wrong at a glance, or a better glyph turns up | The same, and [research-gauge.md](research-gauge.md) |
| Five-hour colors: stateless pace in v0.1, and every pace number | With v0.1's real usage, before v0.5 adds memory | The same, *The five-hour window: pace* |
| `slim.minimal` showing the five-hour window only when yellow or red | The segment flickers on and off near the yellow edge and the line jumps; or stateful pace lands in v0.5 | [views/slim.minimal](views/slim.minimal/mockup.md), open question 3 |
| Unknown context shown as a dim empty gauge and `--%` (`slim.core` v3) | When someone new reads the line (R3's two-second test), or a harness never reports context and `--%` stays all session | [views/slim.core](views/slim.core/mockup.md), *Before the first response* |
| Leaving lines too long to the harness, which cuts the end with `…`; only branch is fitted (R2) | A second harness that does not cut long lines, or the cut end looks wrong in real narrow panes | [requirements.md](../requirements.md), R2 |
| A Homebrew tap per organization, over one shared tap for the Luma family | When tools move between organizations, or people ask for every Luma tool in one place | [release-plan.md](release-plan.md), *How people install Luma HUD* |
| The installer served from GitHub, attached to each release, with no address of our own | When a short address is wanted, such as for a website; it can point at the per-release script, as uv's does | [research-installer.md](research-installer.md) |
| The installer checks checksums only: no careful path, no attestation check | When Luma HUD has real users, or a release is ever tampered with | [research-installer.md](research-installer.md), *Checking what it downloads* |
| Debug mode's numbers: an hour by default, files rotating at 10 MB, the `log/` folder kept under 100 MB | After the first real use measures a debug line's size and the update rate | [research-cli.md](research-cli.md), *Debugging* |
| The five-hour label, `5h 37%` | When someone new reads the line (R3's two-second test) | The same, *How the five-hour window is labelled* |
| R7's 50 ms typical and 150 ms ceiling, recommended by an agent from a 100 ms noticing threshold and Claude Code's 300 ms cancel window, each halved; not measured | Renders feel slow or the line goes stale; or someone measures render times and update gaps with debug mode | [requirements.md](../requirements.md), R7 |
| Collection's 40 ms deadline, and Git with no cache | A large repository where `git status` misses 40 ms and the `*` turns into `?` too often; then the 5-second cache Claude Code's documentation recommends | [ADR-0015](../decisions/ADR-0015-the-collection-contract.md) |
| Branch fitting the terminal's room, up to 50 columns | With real branch names in split panes; branch shipped in v0.2.0 | The same, *Truncating long branch names* |
| The middle cut when a branch has no key | With real branch names from active repositories | The same |
| The renderer stripping control characters from every segment's text | If stripping ever removes something legitimate | [ADR-0019](../decisions/ADR-0019-the-segment-contract-data-in-styled-text-out.md) |
| `install` editing a settings file a dotfiles manager generates | When someone's manager reverts the change. `install` and `doctor` could detect a managed file, such as with `chezmoi source-path`, and say to add the entry to its source instead. | [research-cli.md](research-cli.md) |
| A missed read hides the value, even when a good one was cached | When a slow-changing collected value arrives, or a missed deadline hides something that had not changed. Never for fast-changing values such as branch. Needs a staleness limit, a not-fresh mark, or a choice per value, since it bends the glossary's *Unknown*. | [ADR-0015](../decisions/ADR-0015-the-collection-contract.md) |


**Housekeeping still open:** the Formative
row in prior-art.md trimmed to a pointer at principle 9; three bare "Luma"s
in programming-language-selection.md and the catalog; bundle identifiers in
the CLI style guide's example listings; phase 7's `compact?` hint, which
predates context used being about resetting rather than compacting.

## Phases

| # | Phase | Proof |
|---|---|---|
| 0 | Foundations | Tests pass without Claude Code; a fixture harness snapshot renders a candidate line |
| 1 | What goes on the line | Three candidate lines, each argued from evidence, ready to try |
| 2 | The line, from the harness snapshot alone | Each candidate used for days as the only status line; `slim.core` decided by record |
| 3 | Git, bounded | The line renders in time with `git` replaced by a 5-second sleep |
| 4 | Settings | Every segment can be turned off and every threshold moved; every setting has a description |
| 5 | Expand and collapse | Summon the full view and dismiss it, each within one update |
| 6 | Releasing | Each release in [release-plan.md](release-plan.md), tagged, installable from the README with one download and one settings entry |
| | *Completing the MVP* | |
| 7 | Formative signals | A hint appears at a threshold; each segment in `slim.core` names its decision |
| 8 | Views, and closing on its own | R34 and R35 decided, and whichever is kept, built and proven |
| 9 | The release that completes the MVP | Everything in the goal, in a v0.x release a newcomer can set up from the README |

### Phase 0 — Foundations

*Done 2026-12-17, for v0.1.* Still open from this phase: fixtures captured
from real sessions (the corpus today is synthetic, scrubbed snapshots); the
message shape check from output-patterns section 5; the normalized snapshot
beyond v0.1's fields; a record for color schemes (v0.1 has one, built in,
with amber for `warn`).

**Agree first:**
- The segment interface: a function from the normalized snapshot and collected data to a
  string, empty to hide; the renderer joins the segments that are on, in
  priority order. Segment parts, style classes and color schemes are explored in
  [research-segment.md](research-segment.md).
- A first candidate line to build against, so phase 0 has something to
  render: model with effort, context used as a gauge and percentage, the
  usage windows when present. Not `slim.core`; phase 1 proposes the
  candidates and phase 2 decides. **Agreed 2026-12-17:** candidate B
  without branch, which needs Git (phase 3). On an API-key account, cost
  takes the five-hour window's place.
- The separator, the gauge glyphs and width, and the default threshold tables
  for context used and the usage windows. The gauge research points at `▓`
  on `░` at five cells.
- Color schemes: which ship, the default one working on both backgrounds,
  and `NO_COLOR` forcing none with no SGR at all. Color modes (full, muted,
  none) are retired into color schemes; the position is in
  research-segment.md, *Styling*. It needs a record.
- The fallback line when the harness snapshot is unreadable: the model name, or the
  command name when even that is missing.
- A test corpus: harness snapshots captured from real sessions at each stage (before
  the first response, mid-session, after `/compact`, API-key account, 1M
  window), kept as fixtures so no test needs Claude Code.

**Agreed,** as decision records in [docs/decisions](../decisions/README.md):
- [ADR-0005](../decisions/ADR-0005-the-command-is-luma-hud-with-hud-as-the-name-to-type.md) The command is `luma-hud`, with `hud` as the name to type
- [ADR-0006](../decisions/ADR-0006-design-the-command-line-against-clig-dev.md) Design the command line against clig.dev, with the house policies copied in
- [ADR-0007](../decisions/ADR-0007-write-go-to-the-ranked-guides.md) Write Go to the ranked guides, checked by `scripts/check`
- [ADR-0008](../decisions/ADR-0008-where-configuration-lives.md) Configuration lives in `.luma/config` and under `~/.config/luma/luma-hud`, following XDG
- [ADR-0009](../decisions/ADR-0009-package-layout.md) Package layout, with each harness behind its own package
- [ADR-0011](../decisions/archived/ADR-0011-mock-up-every-view-before-implementing-it.md) Mock up every view before implementing it
- [ADR-0012](../decisions/ADR-0012-stay-on-v0-until-stable.md) Stay on v0.x until stable, MVP included
- [ADR-0013](../decisions/archived/ADR-0013-the-segment-contract.md) The segment contract: data in, segment parts out
- [ADR-0014](../decisions/archived/ADR-0014-views-and-view-layouts.md) A view is data: a view layout of segment groups, remembered per session
- [ADR-0015](../decisions/ADR-0015-the-collection-contract.md) The renderer collects before it renders, under one deadline
- [ADR-0016](../decisions/archived/ADR-0016-the-command-line.md) The command line: its commands, by release, built on Cobra

**Pieces:**
- 0a. Glossary and requirements updated with what phase 0 agreed.
- 0b. The Go module, `scripts/check` and `.golangci.yml` from the
  [mechanical-floor](../policy/mechanical-floor.md) policy, including
  the message shape check that [output-patterns](../policy/output-patterns.md) section 5 describes.
- 0c. The normalized snapshot type for every field the prior-art survey lists, with
  null and absent handled as the harness documents.
- 0d. The segment interface, the renderer, and the fallback line.
- 0d′. The paths and the settings resolution function from ADR-0008, with
  only built-in defaults behind it until phase 4.
- 0e. The fixture corpus and a test that renders each fixture.

**Proof:** `go test ./...` passes with no Claude Code present; each fixture
renders the first candidate line; a malformed harness snapshot renders the fallback and exits 0.

### Phase 1 — What goes on the line

The most important design question in the project, answered with evidence
rather than by fiat. Its output is a design document, `research-hud.md`, with the
candidates, the evidence for each segment, and a Results table that phase 2
fills.

**Agree first:**
- The question each segment must answer to earn a place: which decision does
  it change, for whom, how often (R20, R25, and the vision's information
  value test).
- The evidence to weigh: what the field converges on
  ([prior-art.md](prior-art.md)); the catalog's Essential rows, all Draft;
  what the harness supplies natively, so the candidate costs nothing to
  collect; what the harness already shows on its own, so the line does not
  duplicate it; what popular tools in and beyond this field show by default
  and why; and published evidence on glanceable displays, visual encoding,
  alert fatigue and feedback that changes behaviour.
- How many candidates to try: three, each a different bet. For example, one
  that is the field's consensus; one that is only what informs a decision in
  the next few minutes; one that leans formative, with a hint in place of a
  segment.

**Pieces:**
- 1a. An exploration exercise, by the maintainer and the agent: every
  candidate segment the harness snapshot and Git can supply, scored for the decision
  it informs, how often, its width, when it is absent, and its cost; then a
  first guess at the best one line, with the arithmetic that shows it fits.
- 1b. Research, by agents, in two directions: what popular projects show by
  default and what their authors and users say about it, in this field and
  in shell prompts, multiplexers and editor status bars; and published
  evidence on what makes a persistent display effective: glanceability,
  encoding, item count, alert fatigue, feedback that changes behaviour.
- 1c. `research-hud.md`: the exploration, the research, and the three
  candidate lines, each with its priority order and an argument.
- 1d. Daily use of the first guess, with notes on what was glanced at,
  missed and ignored, running alongside phase 2 rather than before it.

1a, 1b and 1c are done as of 2026-12-17, pending review; the gauge glyphs
moved to their own research document.

**Proof:** three candidate lines, each argued from the evidence in
`research-hud.md`, each renderable from fixtures, ready for phase 2 to try;
and a first guess named among them.

### Phase 2 — The line, from the harness snapshot alone

The thinnest slice good enough to use every day. Nothing collected,
nothing cached: every segment reads the normalized snapshot (ADR-0004). Phase 1's three
candidates are each used for real, and `slim.core` is decided from what
that use shows.

**Agree first:**
- How effort is shown after the model: `Opus (high)` or a short badge.
- What the line shows before the first response, when context used is null.
- How the line truncates when `COLUMNS` is narrow: last segment first, in
  priority order, never wrapping.
- The render budget, set from this phase's measurements and written into R7.

**Pieces:**
- 2a. Model and effort segment.
- 2b. Context used segment: gauge, percentage, threshold colors.
- 2c. Usage-window segments, hidden when absent; reset countdown when a
  reset is within the hour.
- 2d. Truncation to `COLUMNS - 4`, and `NO_COLOR`.
- 2e. The settings entry that makes Luma HUD the harness's status line.
- 2f. Each candidate line used for several days, with render times logged
  and notes on what was glanced at, what was missed, and what was ignored.
- 2g. `slim.core` decided by record, and the chosen rows in the catalog
  moved from Draft to Provisional by the maintainer.

**Proof:** each candidate used for days as the only status line, and
`slim.core` chosen by record with `research-hud.md`'s Results table filled. Every
render within the budget; the line never taller than one row (R1); the
line fitting the terminal it is in, branch cut to the room left (R2); the line
readable in Terminal.app with a stock font (R4).

### Phase 3 — Git, bounded

The first collected segment, and the pattern every later collection follows.

**Agree first:**
- What the Git segment shows: branch and dirty mark. Worktree is after the
  MVP.
- The deadline for `git`, and the cache: keyed by session, invalidated by
  `.git/HEAD` and `.git/index` modification times, removed when stale.
- Whether Git is in `slim.core`.

**Pieces:**
- 3a. The collection interface: a deadline, a cache, and a result that may
  be unknown.
- 3b. The Git segment on it, with `GIT_OPTIONAL_LOCKS=0`.
- 3c. Cache cleanup for sessions no longer open.

**Proof:** with `git` on the path replaced by a script that sleeps 5 s, the
line renders in time without the Git segment (R8). After a day, the cache
directory holds only files for open sessions (R12).

### Phase 4 — Settings

Being agreed in [research-settings.md](research-settings.md); where it and
this phase differ, the research wins once agreed. Agreed so far: a segment
is turned off with `disabled = true` (S2); v0.3 reads only the built-in
defaults and your own `config.toml` (S3); per-model numbers are data in
code, with overrides as `[models.<name>]` (S11).

**Agree first:**
- The settings: a segment on or off, a threshold table per metric, the
  separator, and a plain-text charset. Nothing else (R19). Each placed by
  [add-a-setting](../policy/add-a-setting.md); where they live and how they
  resolve is ADR-0008.
- A companion command that prints the effective settings and which layer
  each value came from.

**Pieces:**
- 4a. The settings files in ADR-0008's layers, read once per render through
  the resolution function, with unknown keys dropped and defaults on any
  error.
- 4b. Segments on and off; priority order from the file.
- 4c. Threshold tables from the file.
- 4d. The settings companion command.

**Proof:** every segment can be turned off and every threshold moved without
rebuilding; a broken settings file renders the default line; every setting
has a description (R19).

### Phase 5 — Expand and collapse

**Agree first:**
- What summons the full view: a companion command writing a state file
  keyed by session is the leading idea, and a skill or slash command that
  runs it from inside Claude Code (R23).
- What the full view shows in v0.1: the line, then the segments that are
  off, then the detail the information value test calls occasional.
- How the full view uses color, given the harness's warning about escape
  codes across lines.

**Pieces:**
- 5a. The expand and collapse companion commands and their state.
- 5b. The full view layout.
- 5c. The skill or slash command.

**Proof:** summon the full view; it shows within the next update. Dismiss
it; the line is back within the next update (R22). The line's render time is
unchanged when no view is summoned.

### Phase 6 — Releasing

*Reworked: v0.1 is now `slim.core` alone, and each later release
adds one thing; see [release-plan.md](release-plan.md).*

**Agree first:** what each release's README promises: which requirements it
meets and which wait. Claude Code only.

**Pieces:**
- 6a. Release builds for macOS and Linux on both architectures, and Windows
  if phase 2's fixtures covered it.
- 6b. Install, by every front door in the release plan's *How people
  install Luma HUD*: a one-line installer, later a Claude Code plugin, and
  `go install`. Homebrew comes after the MVP.
- 6c. The README.

**Proof:** a tagged release that someone new installs from the README alone,
with one download and one settings entry (R13).

## Completing the MVP

After the early releases, the two things that make Luma HUD more than a tidy status line.

### Phase 7 — Formative signals

**Agree first:**
- The first hints: a word at a context threshold, such as `compact?`, and
  what else earns one (R26).
- For each segment in `slim.core`, the decision it informs, written beside it in
  the settings reference (R25).
- What Luma HUD will never do: streaks, scores, badges (R28).

**Pieces:**
- 7a. Hints in threshold tables.
- 7b. The decision each segment informs, in the reference and the README.

**Proof:** context past its warning threshold shows the hint; every
segment in `slim.core` names its decision.

### Phase 8 — Views, and closing on its own

**Agree first:** whether a person can switch between views (R34), and
whether the full view closes on its own (R35). Both are open; this phase
decides them, by record, and builds what is kept.

**Proof:** whichever is kept, proven as its requirement's check says.

### Phase 9 — The release that completes the MVP

Still v0.x (ADR-0012).

**Proof:** everything in the goal, in a tagged release a newcomer can set up
from the README alone.

## After the MVP

Planned for after the MVP is complete, in the same way: agree first, build in
pieces, prove it.

### Homebrew

Moved here from the releases before the MVP by the maintainer on
2026-12-17: the one-line installer covers macOS and Linux first. Agreed
already: a tap per organization, `LumaWorkshop/homebrew-tap`. Still open:
a cask or a formula, how macOS treats an unsigned binary, how `hud` is
created, and Linux. Everything learned is in
[research-homebrew.md](research-homebrew.md).

### Immutable releases

Moved here by the maintainer, after Homebrew. A GitHub
setting that stops anyone changing a published release's files or moving
its tag: prevention where build attestations, already in place, only
detect. It needs the release order flipped first, so GoReleaser publishes
the release with its files attached and the notes are added after with
`gh release edit`. The options, the risks it guards (T4, T14 to T16) and
the new order are in [research-checksums.md](research-checksums.md).

### A cost view

A `full.cost` view. Cost in the usage slot for API-key accounts was moved
here and then back into the MVP by the maintainer on 2026-12-17; it is in
`slim.core`.

### Worktrees

How the branch segment shows a worktree: whether to mark it, strip Claude
Code's default `worktree-` prefix, or show the worktree name and the branch
together, and which mark to use. Deferred from phase 3 by the maintainer on
2026-12-17. Five options and a table of marks are in
[views/slim.core/research.md](views/slim.core/research.md), *Worktree with
branch*. Parallel agents in worktrees are where it matters most.

### A second harness

R36. Chosen by what people use. The proof is the one that matters most to the
vision: `slim.core` renders for the second harness with no change to the
segments, only a new source for the normalized snapshot.

### Trends across sessions

R27. Tokens per task and work handed to agents, over weeks, in a full
view. This is the first thing that needs state beyond a session, so it
reopens ADR-0002's question of what Luma HUD keeps.

### Starship

The open question in the requirements: whether Luma HUD supplies segments to
a Starship profile as well as, or instead of, rendering its own line. Decided
by record once v0.1 exists to compare against.

### From the catalog

Agents and subagent activity, work items, verification results, hooks and
telemetry, each as the catalog describes and each behind a collection with a
deadline. Nothing from this list enters `slim.core` without passing the
information value test and naming its decision.

### Other platforms

Windows, if not covered by v0.1.

## Results

Each phase's proof, recorded as it is run.

| Phase | Date | Result |
|---|---|---|
