# Release plan

How Luma HUD gets from nothing to a complete MVP in small releases, and how
to build the first one without cutting corners that later releases would
pay for. Agreed with the maintainer on 2026-12-17. **Draft.**

> **When this document expires.** It applies from now until the release
> that completes the MVP. Check before relying on it:
>
> - **Latest release tag.** If it is past the last row of *The releases*,
>   this document is history: the tags, the changelog and the decision
>   records are the truth.
> - **The seams.** Once every seam in *Building without cutting corners*
>   has a decision record and code, that section is history; the records
>   bind, and this table only explains why they were written first.
> - **Last checked:** 2026-12-19: v0.6.0 released, views and presets.
>
> Whoever finds it stale updates *Last checked*, or marks the document
> history at the top. Do not quietly follow a plan that has been overtaken.

Terms are the [glossary](../glossary.md)'s. The phases, which are the work
inside each release, are in the [MVP roadmap](mvp-roadmap.md).

## Versions

Luma HUD stays on **v0.x** for a long time: through the MVP and well past
it, until it is stable and breaking changes have become unlikely. Completing
the MVP does not make it v1.0. See ADR-0012.

## The releases

Each release adds one thing people notice. Each segment group and preset it
changes or adds is mocked up and accepted before code (ADR-0020).

| Release | Adds | Why this order | Roadmap phases | Mockups to accept first |
|---|---|---|---|---|
| **v0.1** | `slim.core`: model and effort, the context gauge, the five-hour window or, on API-key accounts, cost. Built-in defaults; stateless pace. Commands: `render`, `install`, `uninstall`, `doctor`, `help` ([research-cli.md](research-cli.md)). | Native data only: the smallest useful thing. Real use starts the clock on tuning everything. | 0, and 2 for `slim.core` alone | `slim.core` v2 |
| **v0.2**, released 2026-12-17; v0.2.1 on 2026-12-18 | Branch and `*` in `slim.core`: the middle cut, fitted to the terminal up to 50 columns | The first collected value, Git, under a deadline; the most wanted addition. | 3 | `slim.core` v5 (v3 is context never hiding, v4 yellow by model family) |
| **v0.3**, released 2026-12-18 | Settings, with `hud set`, `unset` and `settings`: thresholds, the separator, the branch cap, the log's total size (`log.max_size`), segment parts on or off, `style.scheme` with `default` and `none`, `slim.minimal`. The muted color pair is proposed separately (S10). | The settings people reach for first: thresholds, the separator, the branch cap (R19). | 4 | `slim.minimal` v1 |
| **Before v0.4** | An audit of every document and all code for the old terms and concepts: slim and full views, segment parts, part paths, threshold tables, *item*, `slim.core` as a view. Each is cleaned up or marked as history. | The pivot changed the vocabulary and the model (mvp-pivot-proposal.md); v0.4's code should start from documents that say only what is true now. Research and archived records keep their history on purpose. | None | None |
| **v0.4**, released 2026-12-18 | **The new model:** segments without parts, segment groups, facets as tags; each segment never, always or auto, by curated conditions; the required model; the preferred line max, with falling, backfill and shrinking; the facets model, context, usage, Git and cost. **v0.3's setting keys are not carried over:** an old key is reported as unknown. | Everything after builds on it. Agreed with the maintainer on 2026-12-18, through the pivot. Presets and the project facet split off the same day, as v0.4.1 and v0.4.2, so the built model shipped first. | 5 |
| **v0.4.1**, released 2026-12-19 | **The balanced look by default:** the gauge and tokens of the auto-compact window, `▓▓▓░░░░░ 168K/400K`, the percent off; the three presets designed, minimal, balanced and detailed, with balanced's choices as the defaults | Split from v0.4 on 2026-12-18. Applying a preset moved to v0.6 with the maintainer on 2026-12-19: applying a preset and loading a view are one act, best designed once | 5 |
| **v0.4.2**, released 2026-12-19 | **The project facet**, designed and mocked up first; and `starts_from_line`, placing a segment group on a line or lower | Split from v0.4 on 2026-12-18 | 5 |
| **v0.5**, released 2026-12-19 | **Talking to the agent:** the skill; `--session` for one session; `print` with `--last`, `--session`, `--with` and `--without`; `render` keeping each session's last update; and, from the agent interface's plan, `explain`, `segments`, `print --labels`, `--given`, `--frozen` and `--from` | The main way people change the HUD; needs v0.4's model to change | 6 | None |
| **v0.6**, released 2026-12-19 | **Views and presets:** save, load and list views, and apply the presets minimal, balanced and detailed beside them; any view or preset as the starting point; the *meta* facet, showing the view in use | Needs the skill and the settings; *meta* only makes sense with views | 7 | *meta*'s segment group |
| **v0.7** | **Display choices:** the color schemes no-color, dark, dark-dim, light and light-dim, and class colors per scheme; the gauge's cells, 5 to 10; context's tokens segment | Small and independent | 8 | Context's segment group, revised |
| **v0.8** | **Pace with memory,** stateful (and remembering a session's usage windows, so cost never shows for a subscriber: not on resume, not after `/clear`, not mid-session when an update arrives without usage windows; see `slim.core`'s changelog, v3): bursting, warn before critical, a fast burn warned in time, a slow overrun turned critical before it runs out, smoothing; the seven-day window when off pace. | Needs a small cache of samples; three more releases of stateless pace show what is needed first. Placed after display choices by the maintainer, 2026-12-18. | 9 | Usage's segment group, revised |
| **v0.x, MVP complete** | Formative hints, through conditions, and whatever the goal still lacks | What the roadmap calls the MVP. Still v0.x. | 10 and 11 | As needed |
| Later | Worktrees, the cache, task, approvals and agents facets, a second harness, trends | Already in the roadmap's *After the MVP*. | | |

**v0.1's decisions, before code:**

| # | Status | Decision | Answer |
|---|---|---|---|
| 1 | Decided 2026-12-17 | Accept the `slim.core` mockup (ADR-0011) | `slim.core` v1 accepted, then v2, the version v0.1 implements |
| 2 | Decided 2026-12-17 | The fallback line | Whatever can still be shown; when nothing can, `[Error] run: luma-hud doctor` |
| 3 | Decided 2026-12-17, to revisit | The gauge | `▓` on `░`, eight cells |
| 4 | Decided 2026-12-17 | The separator | `\|` by default, set by `layout.separator.default` |
| 5 | Decided 2026-12-17, to revisit | Context colors | Yellow at 120K tokens or half the auto-compact window; red when compaction is within 40K tokens or 10% of it |
| 6 | Decided 2026-12-17 | Five-hour colors | Stateless pace for v0.1, the rule in segment-groups/usage_overview/research.md; memory in v0.5 |

## How people install Luma HUD

Agreed with the maintainer on 2026-12-17: **support every front door
eventually**, so that installing is seamless for people who are not
developers, not only for those who are. All but `go install` stand on one
foundation: **prebuilt release binaries** for macOS and Linux, on Apple
silicon and Intel, built automatically when a version is tagged.

| Front door | What the person does | For | Against |
|---|---|---|---|
| Homebrew | `brew install lumaworkshop/tap/luma-hud`, then `luma-hud install` | The standard on macOS; updates with `brew upgrade`; creates `hud`, as ADR-0005 plans | Needs Homebrew, which many Mac developers have and non-developers may not |
| One-line installer | Paste one line: `curl -fsSL https://github.com/LumaWorkshop/luma-hud/releases/latest/download/install.sh \| sh`, the script attached to each release ([research-installer.md](research-installer.md)) | No prerequisites: the script downloads the right binary, puts it on `PATH`, creates `hud`, and runs `luma-hud install`. One step, end to end. | Some people rightly distrust piping a script into a shell; it needs a published, readable script, kept in this repository |
| Claude Code plugin | Inside Claude Code: install the plugin, run its setup command | Never leaves Claude Code, where these users already are; claude-hud installs this way | Plugins are not built to ship binaries, so its setup still downloads one; more moving parts, best after the others exist |
| `go install` | `go install github.com/lumaworkshop/luma-hud/cmd/luma-hud@latest` | Works today | For Go developers only |

**Order:** release binaries first, since the rest depend on them; then the
one-line installer, the default in [setup.md](../setup.md) for anyone;
the Claude Code plugin after it has proven out. Homebrew comes after the
MVP, moved there by the maintainer; the roadmap's *After the
MVP* says what is agreed and open.
`go install` stays, listed last. Which of these the v0.1.0 tag waits for is
the maintainer's call.

**Release binaries** are built by GoReleaser in GitHub Actions, on version
tags only, from v0.1.3 on, with checksums and a GitHub build attestation
for each. Agreed with the maintainer on 2026-12-17; the options weighed
are in [research-checksums.md](research-checksums.md).

**The Homebrew tap is per organization**: Luma HUD's is
`LumaWorkshop/homebrew-tap`, and each organization in the Luma family that
ships a tool keeps its own. Agreed with the maintainer on 2026-12-17, over
one shared tap for the whole family:

| | A tap per organization | One shared tap |
|---|---|---|
| The install command | Names the organization the tool lives in | Names one organization for every tool |
| A leaked release token | Reaches that organization's tools only | Reaches every tool's formula, unless a GitHub App issues short-lived tokens |
| Every tool at once | No single list; a page would list them | One `brew tap` lists them all |
| A tool moving organization | Its cask moves taps, with a `tap_migrations` entry | Nothing changes |

Neither is final: Homebrew moves a cask between taps with `tap_migrations`,
and existing installs follow it.
What goes in the tap, and how macOS treats it, is in
[research-homebrew.md](research-homebrew.md).

**Maintainers** run their clone's build instead, kept current by
`scripts/check` with nothing to reinstall
([maintainers.md](../maintainers.md)). Pulling is deliberately manual: no
hook rebuilds after a pull, since what arrives is not yet checked.

## Building without cutting corners

The risk of shipping one small thing first: code shaped only for it, which
the next releases must tear up. The answer is a **walking skeleton**: v0.1
is thin, but goes through every layer, so each seam later releases plug
into exists from the start, even with only one thing in it. Later releases
then add code rather than reshape it.

| Seam | If v0.1 cuts the corner | What later pays | What v0.1 does instead |
|---|---|---|---|
| **Harness to normalized snapshot** | Segments read Claude Code's JSON | Every segment, when a second harness comes | Decided: ADR-0009 |
| **Segment contract** | Segments return colored strings | Every segment, when segment parts, emphasis and the gauge come | Segments return segment parts: a name, text, a style class, emphasis, and a gauge kind with props, per [research-segment.md](research-segment.md). Recorded as ADR-0013, draft. |
| **Collection** | Segments read the clock or call Git | All of v0.2 | The renderer gathers collected values under a deadline. v0.1 has one, the clock, which pace needs. Git joins it in v0.2. Recorded as ADR-0015, draft. |
| **Views and view layouts** | One hard-coded line | The renderer, when `slim.minimal` and full views come | The renderer draws a view definition: a view layout of segment groups and the separator. `slim.core` ships as data. Recorded as ADR-0014, draft. |
| **Styling** | Colors inside segments | Every segment, when color schemes come | A style class and emphasis, mapped by one color scheme; `NO_COLOR` means none. |
| **Settings** | Constants scattered through the code | Every default, in v0.3 | ADR-0008's one resolution function from the start, built-in defaults its only layer, keys that are part paths. |
| **State** | Pace logic inside the five-hour segment | That segment, in v0.5 | Pace is computed outside the segment and handed in, so adding the cache changes one producer, not the segment. |
| **Command line** | Only "render and exit" | The main package, when companion commands come | Cobra, commands built in functions, help in the style guide's format. Recorded as ADR-0016, draft. |

**Cheap to change later, so not blocking v0.1:** threshold numbers, the
shortening rule, what full views contain, the installer, packaging.

**Four records first**, each mostly turning agreed research into a record:
the segment contract, views and view layouts, the collection contract, and
the command-line library. Then the skeleton, with one test per mockup
variant (ADR-0011), which is what keeps later refactoring safe.

Some refactoring will still happen; no one gets every seam right blind.
With these in place it stays local: one package, not the whole tree.
