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

Point Claude Code's status line at Luma HUD once. From then on, it shows
what matters about the session, in the lines you prefer, in time for every
update: one line by default, with more appearing when something becomes
relevant. You change what it shows by asking the agent in your own words.
It is good enough to use every day from the first release, and better than a
minimal hand-written status line in every way the requirements name.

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
- **Show what matters, in the lines a person prefers** (ADR-0017). Each
  segment shows never, always or auto; the composite grows to show
  what was asked for, and the agent helps keep it within the preferred line
  max (R1).
- **Every collection is bounded.** A deadline, a cache, and a segment that
  hides itself rather than holding up the line (R8).
- **Always a line.** Whatever the input, the renderer prints something and
  exits 0 (R9).
- **Control over what matters, not over how it looks** (principle 10, R19).
  A person chooses what shows and how much room it takes; Luma HUD designs
  the layout, and offers a few display choices that matter.
- **Formative over informative.** Each segment names the decision it informs
  (R25). A hint is worth more than a color.
- **Measure, then set the budget.** R7's 50 ms is a placeholder until real
  renders are measured; v0.3 measured about 3 ms.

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

*Updated 2026-12-19: v0.6.0 is released.* If this date is far behind the latest commit, this section
is stale: check the release plan's *Last checked* and the commit log before
trusting it.

**v0.6.0 is released**
([release](https://github.com/LumaWorkshop/luma-hud/releases/tag/v0.6.0)):
views and presets, `hud view`, a preset a view built into Luma HUD and
followed until a person saves their own over it; on v0.5.0's changing
the status line by asking Claude, through the `hud` skill, with
one-session changes, `print`, `explain` and `segments`; on v0.4.2's
project folder and segment groups that start from a lower line, and
v0.4's new model, five segment groups each shown never, always or auto,
fitted to the terminal and the preferred line max, installed with one line,
no Go needed ([setup.md](../setup.md)). v0.3's views and setting keys are
gone. Releases follow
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
| v0.4.0 | The new model: model, context, usage, cost and Git as segment groups; `show`, `show_when`, `color_when`; fitting to lines; Git behind and ahead; the seven-day window; context as tokens of the auto-compact window |
| v0.4.1 | The balanced look by default: the gauge and tokens of the auto-compact window, the percent off; the presets minimal, balanced and detailed designed; a ticket key exactly as wide as its room shown whole |
| v0.4.2 | The project facet: the folder the session started in, before the branch, `luma-hud main`; `starts_from_line`, placing a segment group on a line or lower; principle 10 and P41: segment groups move like widgets |
| v0.5.0 | Talking to the agent: the `hud` skill, installed by `install` with its allow rule, and as a plugin; `--session` on `set`, `unset` and `settings`; `render` keeping each session's last update; `print` with `--labels`, `--with`, `--given`, `--frozen` and `--from`; `explain`; `segments`; `--filter facet=`; the pipeline from design to program, and `scripts/skill-test` |
| v0.6.0 | Views and presets: `hud view list`, `load`, `save` and `delete`; presets as views built into Luma HUD, followed, `preset:<name>`; `view.active`, unsaved changes and `view.unsaved_changes`; a view's own line max, `layout.line_max`; `starts_new_line`; the *meta* facet, `view: reviewing*`; `print --force-color`; the skill's views |

| What exists, as of v0.6 | Where |
|---|---|
| `luma-hud render`: the composite from the harness snapshot, Git and the settings, about 3 ms a render; each session's last update kept for `print` | `cmd/luma-hud/render.go`, `lastupdate.go` |
| Settings resolved in layers: the defaults, the view in effect, `config.toml`, a session's own file; a bad file never costs the line | `internal/config/`, [views/research.md](views/research.md) |
| Seven segment groups, each a provisional design and every variant a test: model, context, usage, cost, project, Git, meta | `internal/segment/`, [segment-groups/](segment-groups/) |
| Fitting: priority order, falling, backfill, shrinking at the line max, `starts_from_line`, `starts_new_line` | `internal/render/fit.go`, [research-lines.md](research-lines.md) |
| Git read under a 40 ms deadline, never the network or the index lock | `internal/collect/git.go`, ADR-0015 |
| Views and presets: `hud view`, presets as views built in and followed, unsaved changes, a view's own line max | `cmd/luma-hud/view.go`, `internal/config/views.go`, `presets.go` |
| Seeing and changing: `print`, `explain`, `segments`, `settings`, `set`, `unset`, one-session changes with `--session` | `cmd/luma-hud/` |
| The `hud` skill, built in and installed with its allow rule, or as a plugin | `skills/hud/`, `.claude-plugin/`, [agent-interface/](agent-interface/) |
| `install`, `uninstall`, `doctor`, `debug` | `cmd/luma-hud/setup.go`, `doctor.go`, `debug.go` |
| The pipeline from design to code: `tools/designcheck` warns when a design is ahead | [pipeline.md](pipeline.md) |
| Tests for every design variant; the skill's free checks in `scripts/check`; `scripts/skill-test`, run when the maintainer approves | `scripts/check`, run by CI on every push to `main` |
| Releases built, attested and install-checked on five platforms | `.github/workflows/`, [research-ci.md](research-ci.md) |

**Records:** listed under *Decided so far*; each record's front matter
says its stage. ADR-0010 was withdrawn unreviewed. The four written before
code: the segment contract (ADR-0013), views and view layouts (ADR-0014),
collection (ADR-0015), the command line on Cobra (ADR-0016).

**Next, in order:**

1. **v0.7: display choices,** phase 8. Phase 7 is done: v0.6.0 shipped
   it, by the plan in [views/plan.md](views/plan.md). To start it as v0.5
   and v0.6 were started: a design home with `work.md`, the phase's
   *Agree first* one question at a time, a design, a plan reviewed, then
   the build. **Check first:** 8b, the gauge's cells from 5 to 10, and 8c,
   context's tokens segment, look built already, in v0.4
   (`context.gauge.cells`, `context.tokens`); if so, phase 8 is the color
   schemes alone.

Then v0.5 to v0.8, phases 6 to 9, in [release-plan.md](release-plan.md).
The audit for old terms and concepts is done in the documents, 2026-12-18;
its code part went with v0.4.

**`docs/design/views/` retired early, on 2026-12-19,** with the maintainer:
the old slim and full views moved to `views/archived/`, so `views/` is
v0.6's home. The plan before was this: **after display choices, phase 8: retire `docs/design/views/`.** Until then it stays
as it is, and much of it is copied into the new `segment-groups/` mockups
(ADR-0020); retiring it means archiving `slim.core` and `slim.minimal` once
the presets and segment groups cover them. Agreed with the maintainer on
2026-12-18, first for before the MVP release, then moved to after display
choices the same day.

**The audit's approach,** agreed the same day: research documents are
brought up to the new model, so an old plan never reads as the current one and
old design does not bleed into code, with what was superseded summed up in
their dead ends; the current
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

**Waiting on the maintainer's word,** raised 2026-12-18:
- The glossary's *Segment*: its approved wording says "one piece of
  content"; proposed instead, "one string of styled text, or one gauge, in
  the composite", matching ADR-0019.
- The catalog's *Detached HEAD*: written as "Low; High when HEAD is
  detached" by an agent, mapping the old *Conditional* rating; not reviewed
  with the maintainer like the other rows.

**To revisit.** Choices made on today's best evidence, each to be
challenged when its trigger comes. Whoever revisits one records the outcome
where the research lives.

| Choice | Revisit when | Research |
|---|---|---|
| Cost's warn and critical amounts per session, not per day, $3 and $8, a guess | After the MVP, with state across sessions: a daily budget, as people think of one, with amounts set from the daily figures | [segment-groups/cost_overview/research.md](segment-groups/cost_overview/research.md), *Ideas for later* |
| Pace's curve fixed in code, with no knob to tune it | After the MVP, once use shows it needs tuning: `usage.pace.warn_sensitivity` and `critical_sensitivity`, with per-window overrides | [segment-groups/usage_overview/research.md](segment-groups/usage_overview/research.md), *Ideas for later* |
| Pace colors computed fresh each update, so they can flicker near a line | After the MVP: hysteresis, a lower line to turn back, with the last color stored per session; then acceleration and deceleration with memory (v0.8) | [segment-groups/usage_overview/research.md](segment-groups/usage_overview/research.md), *Ideas for later* |
| The five-hour window hidden for the moment it resets | After the MVP, with memory between updates: hold its place on a subscription, which can then be told from an API-key account | [segment-groups/usage_overview/research.md](segment-groups/usage_overview/research.md), *Agreed* |
| Compaction's margins: how much room amber and red leave before compaction, fixed numbers of tokens, the same on every model and window, for the MVP (SGR14) | After the MVP: measured from Luma HUD's own logs, growth per update in the last stretch before compaction, in sessions that reached it; only the figures go in the research, never the sessions. Then estimated from the rate of use, with memory between updates (SGR10) | [segment-groups/context_overview/research.md](segment-groups/context_overview/research.md), *Compaction close: tokens or a share* |
| The auto-compact window taken as a likely size (200K, 400K, 1M, the model's window or `CLAUDE_CODE_AUTO_COMPACT_WINDOW`) when tokens over Claude Code's rounded share allow it, so it does not wobble | After the MVP, for a more elegant way that needs no guess: Claude Code sending the window, its share with decimals, or the window read once and kept | [segment-groups/context_overview/research.md](segment-groups/context_overview/research.md), *Agreed* |
| The auto-compact window shown as tokens with the window, `42% 168K/400K`, on by default | If a window of its own reads better, such as `42% of 400K` | [segment-groups/context_overview/research.md](segment-groups/context_overview/research.md), *Two windows* |
| No segment groups inside segment groups in the MVP; a join rule instead (P39, P40) | Two segment groups must never be apart, yet cannot be one segment group | [mvp-pivot-proposal.md](mvp-pivot-proposal.md), P39 |
| Context colors: yellow where the model family's measured quality falls by a tenth, Opus 128K and Sonnet 32K (v4); red within 40K tokens or 10% of compaction | Context Arena or another source publishes per-length results for the 5.5 models; a new model generation ships; Claude Code changes `used_percentage` or auto-compact; or yellow still feels wrong in use. Being tried for a few days from 2026-12-17: does yellow prompt a reset? The maintainer expects to revisit how yellow and red work; models nobody knows, model names and one normalizer for every harness are gathered for then. | [segment-groups/context_overview/research.md](segment-groups/context_overview/research.md), *What context used is for* and *For the revisit: models, names and the unknown* |
| Color reaching the value only (`style.reach = value`), and amber for `warn` | After trying both reaches over time; on a light background | [views/slim.core](views/archived/slim.core/mockup.md) |
| The gauge: eight cells, shade on shade | When it reads wrong at a glance, or a better glyph turns up | The same, and [research-gauge.md](research-gauge.md) |
| Five-hour colors: stateless pace in v0.1, and every pace number | With real usage, before pace with memory in v0.8 | The same, *The five-hour window: pace* |
| The five-hour window shown only when warn or critical, first in `slim.minimal`, now a *auto* default | The segment flickers on and off near the warn edge and the composite jumps; or pace with memory lands in v0.8 | [views/slim.minimal](views/archived/slim.minimal/mockup.md), open question 3 |
| Unknown context shown as a dim empty gauge and `--%` (`slim.core` v3) | When someone new reads the line (R3's two-second test), or a harness never reports context and `--%` stays all session | [views/slim.core](views/archived/slim.core/mockup.md), *Before the first response* |
| Segment groups falling to the next line, backfill, and shrinking only past the preferred line max (R37 to R40) | Groups moving between lines distracts more than a gap would, then strict order; or a second harness that cuts or wraps lines differently | [mvp-pivot-proposal.md](mvp-pivot-proposal.md), P30; [ADR-0017](../decisions/ADR-0017-show-what-matters-in-the-lines-a-person-prefers.md) |
| A Homebrew tap per organization, over one shared tap for the Luma family | When tools move between organizations, or people ask for every Luma tool in one place | [release-plan.md](release-plan.md), *How people install Luma HUD* |
| The installer served from GitHub, attached to each release, with no address of our own | When a short address is wanted, such as for a website; it can point at the per-release script, as uv's does | [research-installer.md](research-installer.md) |
| The installer checks checksums only: no careful path, no attestation check | When Luma HUD has real users, or a release is ever tampered with | [research-installer.md](research-installer.md), *Checking what it downloads* |
| Debug mode's numbers: an hour by default, files rotating at 10 MB, the `log/` folder kept under 100 MB | After the first real use measures a debug line's size and the update rate | [research-cli.md](research-cli.md), *Debugging* |
| The five-hour label, `5h 37%` | When someone new reads the line (R3's two-second test) | The same, *How the five-hour window is labelled* |
| R7's 50 ms typical and 150 ms ceiling, recommended by an agent from a 100 ms noticing threshold and Claude Code's 300 ms cancel window, each halved; not measured | Renders feel slow or the line goes stale; or someone measures render times and update gaps with debug mode | [requirements.md](../requirements.md), R7 |
| Collection's 40 ms deadline, and Git with no cache | A large repository where `git status` misses 40 ms and the `*` turns into `?` too often; then the 5-second cache Claude Code's documentation recommends | [ADR-0015](../decisions/ADR-0015-the-collection-contract.md) |
| Branch fitting the terminal's room, up to 50 columns | With real branch names in split panes; branch shipped in v0.2.0 | The same, *Truncating long branch names* |
| Wide characters, such as Chinese, Japanese and emoji, counted as one column each, so a branch or model name using them can pass the terminal's edge (R2) | After the MVP, agreed with the maintainer on 2026-12-18: a width table, such as the `rivo/uniseg` package, which also keeps emoji such as 👩‍💻 whole when cutting | [requirements.md](../requirements.md), R2 |
| The agent applying a clearly named color change to the session straight away, with how to undo it, rather than showing the ways first | When the maintainer sees it in use, or a person is surprised by a change they only asked about | [agent-interface/research.md](agent-interface/research.md), *The long test* |
| `install` writing its own copy of the hud skill even when the luma-hud plugin is installed, so the skill can load twice | When someone uses both and it causes trouble: detect the plugin and skip the copy | [agent-interface/research.md](agent-interface/research.md), *Agreed*, *Installing the skill* |
| The view's name on a line of its own when turned on, after everything else | Once tried out: if its own line feels like too much for one short word, put it at the end of a line with room, or last on the last line | [views/research.md](views/research.md), *The view on the line* |
| A view's own line max, `layout.line_max`, optional: unset, the everywhere preference applies | If the agent asks about the same view again and again because people choose "just this once" over keeping it: the choice may be unclear, or the agent should suggest keeping it. Setting it is how a person stops the check-ins for a view, so asking once per view is the design | [views/research.md](views/research.md), *Each view's line max* |
| Keeping a session's changes through an everywhere change by re-applying them with `set --session`, one command per change, with no command or flag of its own | If the agent forgets or half-does it, or another reason for more of the command line turns up: `set --except-session <id>`, or a `hud session` group | [agent-interface/plan.md](agent-interface/plan.md), choice 14 |
| The middle cut when a branch has no key | With real branch names from active repositories | The same |
| The renderer stripping control characters from every segment's text | If stripping ever removes something legitimate | [ADR-0019](../decisions/ADR-0019-the-segment-contract-data-in-styled-text-out.md) |
| `install` editing a settings file a dotfiles manager generates | When someone's manager reverts the change. `install` and `doctor` could detect a managed file, such as with `chezmoi source-path`, and say to add the entry to its source instead. | [research-cli.md](research-cli.md) |
| A missed read hides the value, even when a good one was cached | When a slow-changing collected value arrives, or a missed deadline hides something that had not changed. Never for fast-changing values such as branch. Needs a staleness limit, a not-fresh mark, or a choice per value, since it bends the glossary's *Unknown*. | [ADR-0015](../decisions/ADR-0015-the-collection-contract.md) |


**Housekeeping still open:** the Formative
row in prior-art.md trimmed to a pointer at principle 9; three bare "Luma"s
in programming-language-selection.md and the catalog; bundle identifiers in
the CLI style guide's example listings; phase 10's `compact?` hint, which
predates context used being about resetting rather than compacting.

## Phases

Phases 0 to 4 built v0.1 to v0.3, before the pivot; phase 5 onwards build
the new model, one release each, as the [release plan](release-plan.md)
orders them. Every phase runs as *How we work* says: agree first, build in
pieces, prove it.

| # | Phase | Release | Proof |
|---|---|---|---|
| 0 | Foundations | v0.1 | Done: tests pass without Claude Code; a fixture renders the first line |
| 1 | What goes on the line | v0.1 | Done: [research-hud.md](research-hud.md); candidate B became `slim.core` |
| 2 | The line, from the harness snapshot alone | v0.1 | Done: `slim.core`, shipped |
| 3 | Git, bounded | v0.2 | Done: the line renders in time with `git` replaced by a 5-second sleep |
| 4 | Settings | v0.3 | Done: settings in `config.toml`, a bad file never costs the line |
| 5 | The new model | v0.4 | Done: segments shown never, always or auto; groups that fall, backfill and shrink; v0.4.0 to v0.4.2 |
| 6 | Talking to the agent | v0.5 | Done: a change asked for in words reaches the composite, everywhere or for one session; v0.5.0 |
| 7 | Views | v0.6 | Done: a view saved, loaded and listed beside the presets; the *meta* facet shows it; v0.6.0 |
| 8 | Display choices | v0.7 | Each color scheme, and gauge cells from 5 to 10, render as their mockups show |
| 9 | Pace with memory | v0.8 | Warn comes before critical on a steady climb; bursting is warned in time |
| | *Completing the MVP* | | |
| 10 | Formative signals | | A hint appears where it changes the next action; each segment names its decision |
| 11 | The release that completes the MVP | | Everything in the goal, in a v0.x release a newcomer can set up from the README |

### Done: phases 0 to 4

Recorded in the releases they built, v0.1 to v0.3, and in
[research-hud.md](research-hud.md), [research-gauge.md](research-gauge.md),
[research-settings.md](research-settings.md) and the records. **Still open
from them:** fixtures captured from real sessions and scrubbed, where the
corpus today is synthetic; the message shape check from output-patterns
section 5; the normalized snapshot beyond the fields used so far.

**Releasing,** once a phase of its own, is now how every release is made:
builds for macOS and Linux on both architectures, the one-line installer and
`go install`, attested and install-checked on five platforms
([research-ci.md](research-ci.md), [maintainers.md](../maintainers.md)).

### Phase 5 — The new model

v0.4. The largest piece: segments, segment groups, facets, conditions and
presets, replacing `slim.core` and `slim.minimal` as views.

**Agree first:**
- The segment groups of the MVP's seven facets, model, context, usage, Git,
  cost, project and *meta*, each mocked up in every variant (ADR-0020): its
  segments, their conditions and defaults, join rules, backfill, shrinking
  (proposal, P15, P21, P29). *meta* is designed here and built in phase 7.
- The three presets, each defined, with one mockup (ADR-0020); and the
  starting point, the balanced preset out of the box.
- The segment groups' templates, and what `views/slim.core` hands over.

**Pieces:**
- 5a. Segments without parts, each named `facet.segment_name` and returning
  styled text (ADR-0019); the renderer's groups, join rules and the separator
  as a glyph (ADR-0018).
- 5b. Never, always and auto, with conditions and their tags; the
  required model (ADR-0017).
- 5c. Fitting: the preferred line max, falling, backfill and shrinking by a
  segment's design (R2, R37 to R40).
- 5d. Presets and the starting point. Designed and `provisional` on
  2026-12-19 (`docs/design/presets/`); applying one moved to v0.6, with views.
- 5e. The project facet, new. Shipped in v0.4.2, 2026-12-19.
- 5f. Dropped: v0.3's keys are not translated (research-settings.md,
  *Decided since*).
- 5g. The code's old concepts removed, and `README.md` and `setup.md`
  rewritten for the new model.

**Proof:** every segment group and preset variant renders as its mockup, as
a test; nothing asked for is lost at 60, 80 or 120 columns; R1, R2, R37 to R41 pass their
checks.

**Build order,** agreed with the maintainer on 2026-12-18. The settings'
shape is in [research-settings.md](research-settings.md), *Decided
since*. v0.3's `segment` and `render` move to `internal/legacy/`, which
`render` keeps using until the switch, so the live line does not change
before it; the new code takes the names that stay. `collect`, `config`,
`snapshot` and `harness/claudecode` grow in place, with v0.3's functions
kept beside the new until the switch. Each step is one commit, with
`scripts/check` passing.

| Step | Status | What |
|---|---|---|
| 1 | Done 2026-12-18 | The settings' shape: `show`, `show_when`, condition names, `<facet>.disabled`, `layout.preferred_line_max`, showing apart from color, no translation |
| 2 | Done 2026-12-18 | v0.3's `segment` and `render` moved to `internal/legacy/`; no change in behavior |
| 3 | Done 2026-12-18 | The segment contract: text or a gauge, a level, a class, true conditions, a shrink; each segment's facet, conditions, default and *shows with*. The renderer's showing (required, facet off, never, always, auto) and color (`color_when`, `color_unless_shown`), the same for every segment (R48) |
| 4 | Done 2026-12-18 | Segment groups as data, and one line: joins, `no_separator_after`, the six style classes, dim, blank space, stripping, a crashing segment hidden |
| 5 | Done 2026-12-18 | The new settings rows, each with a check and a description: lists, `show`, `show_when`, `color_when`, `color_unless_shown`, facets off and `layout.preferred_line_max`, made from each segment's design. Each group's numbers join with it, steps 7 to 9 |
| 6 | Done 2026-12-18 | Collection: where compaction runs and its margins; the seven-day window, pace over any window with a nudge at 0, minutes to and since a reset; Git by `git status --porcelain=v2 --branch`, for behind and ahead |
| 7 | Done 2026-12-18 | `group.model` and `group.context_overview`, every variant a test |
| 8 | Done 2026-12-18 | `group.usage_overview` and `group.cost_overview`, every variant a test |
| 9 | Done 2026-12-18 | `group.git_overview`, every variant but shrinking a test |
| 10 | Done 2026-12-18 | Fitting (5c): lines in priority order, falling, backfill, shrinking at the preferred line max; Git's shrinking variants; 60, 80 and 120 columns |
| 11 | Done 2026-12-18 | The switch: `render`, `debug` and `doctor` on the new code; `internal/legacy/`, views, `style.reach` and `disabled` on segments removed. The live line changes here: ask the maintainer first |
| 12 | Done 2026-12-18 | `README.md`, `setup.md`, each design's `implemented:`, this roadmap (5g) |

Left for after these, and where each went: presets and the starting point
(5d), applied by name in v0.6; the project facet (5e), v0.4.2; meta, v0.6;
the color schemes (P34), phase 8; `model.window`, still open.

### Phase 6 — Talking to the agent

v0.5. **Done:** v0.5.0, 2026-12-19, by the plan in
[agent-interface/plan.md](agent-interface/plan.md); the steps in
[agent-interface/work.md](agent-interface/work.md).

**Agree first:**
- The skill: its words, its guidelines G1 to G9 (proposal), and its
  `allowed-tools`.
- Per-session state: what it holds, one-session changes and `render`'s last
  update, and when it is removed (R12).
- Whether the agent can run Claude Code's built-in commands, such as
  `/context`, or only suggest them (proposal, G9).

**Pieces:**
- 6a. `--session` on `set` and `unset`, and one-session changes reaching
  `render` (ADR-0021).
- 6b. `render` keeping each session's last update and width.
- 6c. `print`, with `--last`, `--session`, `--with` and `--without`.
- 6d. The skill.

**Proof:** asking the agent "show me more Git" changes the composite within
the next update, and the agent says what changed and where (R22, R23);
"undo that" restores it (R44); `print --with` shows a change and changes
nothing (R45).

### Phase 7 — Views

v0.6. **Done:** v0.6.0, 2026-12-19, by the plan in
[views/plan.md](views/plan.md); what was agreed, including the answers to
*Agree first*, in [views/research.md](views/research.md).

**Agree first:**
- The names of the view and preset commands (ADR-0021).
- The setting that makes the agent ask before unsaved changes are lost, and
  its name (ADR-0018).
- Whether Luma HUD ships views at all (proposal, P27).

**Pieces:**
- 7a. Save, load and list views, presets beside them; the view in use per
  session; unsaved changes marked.
- 7b. A view or a preset as the starting point.
- 7c. The *meta* facet: the view in use, and whether it has unsaved changes.

**Proof:** load a view, change something, load it again: the saved version
returns (R42); a preset applies many choices in one step (R43); *meta*
shows `review*`.

### Phase 8 — Display choices

v0.7.

**Agree first:** the colors of the dark-dim and light-dim schemes, tried in
real terminals; how a color is written (proposal, P34). `style.reach` and
`branch.cap`, once asked about here (P10), went with v0.4's new model.

**Pieces:**
- 8a. The five color schemes, and each style class's color per scheme.
- 8b. Gauge cells from 5 to 10.
- 8c. Context's tokens segment, `168K` or `168K/400K` (P19).

- 8d. Done early, on 2026-12-19. `docs/design/views/` retired: `slim.core` and `slim.minimal` archived,
  now that the presets and segment groups cover them, display choices
  included.

**Proof:** each scheme renders as its mockup in a dark and a light terminal;
no-color emits no escape codes (R5); nothing in `views/` is still needed.

### Phase 9 — Pace with memory

v0.8. Stateful pace, and remembering a session's usage windows, so cost
never shows for a subscriber: not on resume, not after `/clear`
([release-plan.md](release-plan.md)).

**Agree first:** the record for the new state (R12, ADR-0002); the cache of
samples; how bursting and off pace are told.

**Pieces:**
- 9a. The sample cache, keyed by session, removed when stale.
- 9b. Pace with memory: warn before critical, a fast burn in time, a slow
  overrun before it runs out, smoothing.
- 9c. Usage's *bursting* condition (proposal, P17).

**Proof:** on a steady climb warn comes before critical; a burst is warned
in time; a resumed subscriber session never shows cost.

## Completing the MVP

After those releases, the two things that make Luma HUD more than a tidy
status line.

### Phase 10 — Formative signals

**Agree first:**
- The first hints: a word where it changes the next action, through
  conditions, and what earns one (R26). The `compact?` hint first proposed
  predates context used being about resetting rather than compacting.
- For each segment, the decision it informs, written beside it in the
  settings reference (R25).
- What Luma HUD will never do: streaks, scores, badges (R28).

**Pieces:**
- 10a. Hints, as segments shown when relevant.
- 10b. The decision each segment informs, in the reference and the README.

**Proof:** a hint appears where it changes the next action; every segment
names its decision.

### Phase 11 — The release that completes the MVP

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

### More about cost

Where the money goes, beyond the session's cost, which is in the MVP's cost
facet for API-key accounts. Once a `full.cost` view; now segments in the cost
facet, turned on when wanted.

### Worktrees

How the branch segment shows a worktree: whether to mark it, strip Claude
Code's default `worktree-` prefix, or show the worktree name and the branch
together, and which mark to use. Deferred from phase 3 by the maintainer on
2026-12-17. Five options and a table of marks are in
[the Git segment group's research](segment-groups/git_overview/research.md), *Worktree with
branch*. Parallel agents in worktrees are where it matters most.

### A second harness

R36. Chosen by what people use. The proof is the one that matters most to the
vision: the starting point renders for the second harness with no change to
the segments, only a new source for the normalized snapshot.

### Trends across sessions

R27. Tokens per task and work handed to agents, over weeks, as a later
facet. This is the first thing that needs state beyond a session, so it
reopens ADR-0002's question of what Luma HUD keeps.

### Starship

The open question in the requirements: whether Luma HUD supplies segments to
a Starship profile as well as, or instead of, rendering its own line. Decided
by record once v0.1 exists to compare against.

### From the catalog

Agents and subagent activity, work items, verification results, hooks and
telemetry, each as the catalog describes and each behind a collection with a
deadline. Nothing from this list enters the starting point without passing
the information value test and naming its decision.

### Other platforms

Windows, if not covered by v0.1.

### Machine-readable output

`hud explain` as JSON, the same facts for a program, such as a plugin,
an editor extension or another interface. Only once there is a real use
for it; until then `explain` prints sentences for people and the agent
(agent-interface/plan.md, choice 6).

## Results

Each phase's proof, recorded as it is run.

| Phase | Date | Result |
|---|---|---|
