# HUD research

What goes on the line. Phase 1 of the [MVP roadmap](mvp-roadmap.md): every
candidate segment scored, the research that bears on the choice, and three
candidate lines for phase 2 to try. **Draft, awaiting the maintainer's review.**
The Results table at the end is filled by phase 2.

Terms are the [glossary](../glossary.md)'s. The question each segment must
answer is the [design principles'](design-principles.md) information value test
and principle 9: which decision does it change, for whom, how often.

## Method

Three inputs, then a synthesis:

1. **Exploration.** Every segment the harness snapshot and Git can supply in the first
   release, scored on the dimensions below, and a first guess at the best one
   line with the arithmetic that shows it fits.
2. **What popular projects do.** Default segments of the field's status
   lines, of shell prompts, multiplexers and editor status bars, and what
   their authors and users say about them.
3. **Evidence.** Published findings on glanceable displays, visual encoding,
   how many items a glance holds, alert fatigue, and feedback that changes
   behaviour.

Each candidate segment is scored on:

| Dimension | Meaning |
| --- | --- |
| Decision | What a person does differently on seeing it |
| Horizon | How soon that decision falls due: minutes, this hour, this day, this week |
| Changes | How often the value changes during a session |
| Present | Always, conditionally, or only for some accounts |
| Width | Columns in a typical rendering, and the worst case |
| Cost | Native from the harness snapshot, or collected with a deadline |
| Shown already | Whether the harness displays it on its own, so the line would duplicate it |

## Exploration

### Candidate segments

Scope is the first release: the harness snapshot, plus Git in phase 3. Segments the
catalog rates Essential or High that need hooks, telemetry or integrations are
listed at the end as later candidates.

| Segment | Decision it informs | Horizon | Changes | Present | Width | Cost | Shown already |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Context used** | Compact, clear, or carry on; whether to start a big task now | Minutes | Every turn | Null before first response | `▓▓░░░ 42%` 9; `42%` 3 | Native | Only as a warning near the limit (research pending) |
| **Model** | Whether this task deserves this model; which session this is among several | Hour | Rarely | Always | `Opus 4.5` 8 to `Sonnet 4.5` 10, with version always | Native | At startup and on `/model` (research pending) |
| **Effort** | Lower it for a cheap task, raise it for a hard one | Hour | Rarely | Model-dependent | `(high)` 6; `HI` 2 | Native | Research pending |
| **Five-hour window** | Pace the next hour, switch model, delegate, or stop and wait | Hour | Every turn, slowly | Subscribers only, after first response | `5h 37%` 6; with reset `5h 37% ↻1h20` 13 | Native | No |
| **Seven-day window** | Pace the week; shown only when burning faster than the week can carry | Day | Slowly | Subscribers only, and only off pace | `7d 54% ↑` 8 | Native, pace calculated | No |
| **Session cost** | For API-key accounts, whether to continue; for subscribers, nothing | Hour | Every turn | Always, meaningful only for API-key accounts | `$1.23` 5 | Native | On `/cost` only |
| **Project** | Which project this terminal is, among several sessions | Session | Never | Always | basename, 6 to 20 | Native | Terminal title, often; the prompt, sometimes |
| **Git branch** | Right branch; which worktree among parallel agents | Session | Rarely | In a repository | 4 to 30 | Collected | The shell prompt, when it has one |
| **Dirty mark** | Commit before moving on | Hour | Often | In a repository | `*` 1 | Collected | No |
| **Ahead and behind** | Push or pull | Hour | Occasionally | With an upstream | `↑2↓1` 4 | Collected | No |
| **Worktree** | Which worktree, when the harness made one | Session | Never | Only in a worktree | name, 6 to 20 | Native | Research pending |
| **PR state** | Whether the change is reviewed, approved, draft | Day | Occasionally | Only with a PR | `PR 42 ✔` 7 | Native | No |
| **Lines added and removed** | How large this session's change has grown | Hour | Often | Always | `+120 −30` 8 | Native | No |
| **Duration** | How long this session has run | Day | Constantly | Always | `1h20m` 5 | Native | No |
| **Cache warm** | Whether the next turn pays to rebuild the prompt cache; teaches what breaks it | Minutes | Per turn and on expiry | After first response | `cache ✔` 7 | Native | No |
| **Over 200k** | Costs rise past this threshold on some plans | Minutes | Rarely | Always (boolean) | `200k+` 5 | Native | No |
| **Fast mode, thinking** | That a non-default mode is on | Session | Rarely | Always | badge 1 to 4 | Native | Research pending |
| **Vim mode** | Insert or normal | Seconds | Constantly | Only with vim mode on | `INS` 3 | Native | Yes, unless hidden |
| **Session name** | Which session this is among several | Session | Never | When named | 6 to 30 | Native | Research pending |
| **Subagent name** | That a subagent, not the main agent, is reporting | Minutes | Occasionally | Only inside a subagent | 6 to 15 | Native | Research pending |

Later candidates, outside the first release because they need hooks,
telemetry or an integration: agent state and waiting-for-permission (the
catalog's two Essential rows in that group), active subagents, current work
item, compaction count, test and CI state. Several of them inform a decision
in the next minute, which is the strongest claim a segment can make, and they
are the reason the full view and the later phases exist.

### What the scoring says

**Three segments inform a decision within the hour and are present for most
people:** context used, the five-hour window, and model with effort. They are
the core of any candidate.

**Context used is the only segment that informs a decision within minutes
for everyone.** It changes every turn, its threshold tells a person when to
compact, and every tool in the field puts it on the line. It goes first.

**The seven-day window changes too slowly to earn a place on the line** by
the "changes" dimension, but it is the one number that tells a subscriber
whether tomorrow is in jeopardy, and it costs six columns. Candidate for the
line; strong candidate for the full view if the line is tight.

**Session cost means two different things.** For an API-key account it is
real money and belongs on the line. For a subscriber it is a notional figure
the plan already covers, and showing it teaches nothing. A segment that is
shown only when `rate_limits` is absent would serve both: a line shows cost
or usage windows, never both, and the harness snapshot already says which account
this is.

**Project and branch are identity, not state.** They inform a decision once
per session, when a person switches terminals, and they are often visible
elsewhere: the terminal title, the shell prompt. They earn a place for people
running several sessions at once, which is the audience the vision names.
They go last, so they are the first to be truncated on a narrow terminal, and
they are the segments most worth turning off for someone with one session.

**Cache warm is the one formative segment the harness snapshot supplies today.** A
cold cache after an idle gap, or a miss caused by a tools change, is a lesson
about what makes a turn expensive. It changes a decision only for someone
who knows what it means, which is the argument for a hint rather than a bare
mark.

**Vim mode, duration, lines changed, fast mode and the rest are off by
default.** Each has a real audience and none changes a decision for most
people most of the time. They are a setting, and full-view material.

### Gauge width and glyphs

The gauge is its own research question, with its own document:
[research-gauge.md](research-gauge.md). The first guess there is still open.
What is settled for the line: one gauge, for context used, of 5 to 6 cells,
with the percentage beside it as the exact value. The glyphs, whether the
gauge has sub-cell steps, and whether it has a frame are decided by rendering
candidates in real terminals, not here.

The eighth-block gauge `███▍░` proposed in an earlier draft is withdrawn:
the partial cell is left-aligned, so its blank right side reads as a gap
against a textured empty run, and the solid run merges into one bar and
loses the cell count. Both failures are recorded in the gauge research.

### Color

Context used and the five-hour window each have a threshold table with a
warning and a critical entry, both configurable. Below the warning the
segment is uncolored; at the warning it turns yellow; at the critical it turns
red. The field's defaults cluster at 70 and 85 for context and 75 and 90 for
usage windows; phase 2 tunes them. Color is redundant with the number, so the
line is correct under `NO_COLOR` and in a pipe.

### The seven-day window appears when off pace

The five-hour window is always useful and always shown. The seven-day window
changes slowly and most days says nothing, so it is shown only when a person
is burning faster than the week can carry. The harness snapshot gives `resets_at`;
the window is seven days long; so the elapsed share of the window is known.
When used percentage exceeds elapsed share by a margin, the segment appears:

```
7d 54% ↑
```

The margin is a setting. On pace, the segment is hidden and the seven-day
figure lives in the full view. This is the first calculated value on the
line, and it is a formative signal: it appears when behaviour needs to
change and says nothing otherwise.

### Project and branch

`main*` is the Git branch with a dirty mark. `luma-hud` is the project, the
basename of `workspace.project_dir`. Branch goes last because it is the
longest word on the line and the one that truncates best.

**Project is a candidate, and the research strengthened its case.** It is
identity, not state, and the evidence favors fewer items. But the directory
is visible nowhere else during a session: the shell prompt is hidden while
the harness runs, and the harness sets the terminal tab title to a
conversation summary, not the directory (see *What the harness already
shows*). Codex and Gemini both show the directory in their footers, and
Anthropic names "distinguish several sessions" as a purpose of the status
line. So project stays a live candidate. One candidate line below carries
it and one does not; phase 2 decides from use.

**If project is on, it is capped.** A long name dominates the line out of
proportion to its value, so the segment is cut at a configurable width,
default 16, with a trailing ellipsis: `luma-foreman-pr…`. Budget is not the
reason: the line without project is 47 columns, so a 20-character name still
fits. Trimming a shared prefix such as `luma-` was considered and rejected
for the default; it is the kind of cleverness that surprises someone whose
project is genuinely called `luma`.

**Worktree.** When the harness made a worktree, the harness snapshot carries
`worktree.name` and `worktree.branch`, and they are often the same word.
First guess: the branch segment shows the branch; when a worktree is active
it carries a mark, and shows the worktree name instead when that differs from
the branch. The exact rule is phase 3's, with Git, and goes in the Results
table.

### Width arithmetic

The budget is `COLUMNS - 4`, which is 76 on an 80-column terminal (R2). The
separator is one glyph with a space each side, 3 columns.

First guess, rendered for a subscriber in a repository, on pace, with
project off:

```
Opus 4.5 (high) │ ▓▓░░░ 42% │ 5h 37% │ main*
```

47 columns. With project on, 58:

```
Opus 4.5 (high) │ ▓▓░░░ 42% │ 5h 37% │ luma-hud │ main*
```

| Segment | Columns | Running total |
| --- | --- | --- |
| `Opus 4.5 (high)` | 15 | 15 |
| separator | 3 | 18 |
| `▓▓░░░ 42%` | 9 | 27 |
| separator | 3 | 30 |
| `5h 37%` | 6 | 36 |
| separator | 3 | 39 |
| `luma-hud`, if on | 8 | 47 |
| separator, if on | 3 | 50 |
| `main*` | 5 | 44 or 55 |

44 of 76 with project off, 55 with it on. Off pace, the seven-day segment
adds 11:

```
Opus 4.5 (high) │ ▓▓░░░ 42% │ 5h 37% │ 7d 54% ↑ │ main*
```

Worst case with `Sonnet 4.5 (xhigh)` (18), a capped 16-column project and a
30-column branch is 97, so truncation by priority order is needed: branch
is cut first, then project. The three core segments plus separators are 36
columns and fit any terminal wider than 40.

For an API-key account, usage windows are absent and cost takes the slot:

```
Opus 4.5 (high) │ ▓▓░░░ 42% │ $1.23 │ main*
```

Before the first response, context used is null and its segment is hidden:

```
Opus 4.5 (high) │ main*
```

### First guess

```
Opus 4.5 (high) │ ▓▓░░░ 42% │ 5h 37% │ main*
```

Priority order: model with version and effort, context used, five-hour
window or cost, seven-day window when off pace, project if on, branch. The
argument:

- **Model, version and effort lead** because they are identity: the first
  thing a person checks when they look down, and the field's convention.
- **Context used is the one gauge.** One bar on the line, so the eye has one
  thing to measure. Five or six cells, glyphs per
  [research-gauge.md](research-gauge.md); the percentage beside it is the
  exact value.
- **The five-hour window is always shown, as a number.** Six columns, colored
  at its thresholds. The reset countdown appears only when a reset is within
  the hour.
- **The seven-day window appears only off pace.** Silence when the week is
  fine; a mark when it is not.
- **Cost replaces the usage slot** for API-key accounts, so the line has one
  shape for everyone. *Moved after the MVP and back into it by
  the maintainer on 2026-12-17.*
- **Branch closes the line**, last because it is longest and truncates
  best. Project, if on, sits before it, capped at 16 columns.

Open against this guess, to be settled by the research below and by phase 2's
use: the gauge's glyphs and width, per the gauge research; the default thresholds; the
pace margin for the seven-day window; whether effort belongs in the default
set or is shown only when not the default; whether project belongs on the line at
all, which turns on whether the terminal title shows the directory; and how worktree and branch share a segment.

## What popular projects do

Researched 2026-12-17 from official documentation, source files and issue
trackers. Full citations are inline.

### What the harness already shows

This decides what the line must not duplicate. From
[model-config](https://code.claude.com/docs/en/model-config),
[statusline](https://code.claude.com/docs/en/statusline),
[permission-modes](https://code.claude.com/docs/en/permission-modes),
[interactive-mode](https://code.claude.com/docs/en/interactive-mode),
[costs](https://code.claude.com/docs/en/costs) and the
[changelog](https://raw.githubusercontent.com/anthropics/claude-code/main/CHANGELOG.md):

| Value | Shown natively? | Bearing on the line |
| --- | --- | --- |
| Model | No. Only in the session header at start, in `/status`, or "in the status line, if you have one configured" | **On the line.** The clearest non-duplicating win |
| Effort | Transiently: in the header, and briefly in the footer when changed | **On the line**, beside the model |
| Context used | No persistent indicator. A transient "Context left until auto-compact" warning near the threshold (about 80%, exact current value undocumented). Verbose mode adds a token counter | **On the line.** Two long-running requests in the harness's own tracker ask for exactly this: [#516](https://github.com/anthropics/claude-code/issues/516), [#18456](https://github.com/anthropics/claude-code/issues/18456) |
| Cost | No. `/cost` and `/usage` only; "On Pro, Max, and Ultra, the Estimated cost figure isn't your bill" | **Conditional**: API-key accounts only |
| Usage windows | No persistent display; `/usage` bars and an approaching-limit warning | **On the line** when present |
| Permission mode | **Yes.** A footer badge, always visible since 2.1.203 | Off |
| Vim mode | **Yes.** `-- INSERT --` below the prompt | Off |
| PR state | **Yes.** A clickable `PR #446` footer badge with review-state color, since 2.1.20 | Off |
| Directory | No. The terminal tab title is the conversation summary, not the directory, and the shell prompt is hidden | **Project earns a place** for anyone with several sessions |

The status line "renders in its own row above the built-in footer badges and
doesn't replace them", so anything in the right column marked "Yes" would
appear twice.

On the terminal title: the harness sets it to an auto-generated conversation
summary, and the only control is an environment variable that disables it.
Several open requests ask for the project name instead
([#62384](https://github.com/anthropics/claude-code/issues/62384)). So the
directory is visible nowhere during a session unless the line shows it.

### Default segments across the field

| Tool | Default line(s) | Source |
| --- | --- | --- |
| claude-hud | `[Opus] │ my-project git:(main*)` over `Context █████░░░░░ 45% │ Usage ██░░░░░░░░ 25% (resets in 1h 30m)`. Off by default: cost, effort, duration, tools, agents, todos, cache, session name | [config.ts](https://raw.githubusercontent.com/jarrodwatts/claude-hud/main/src/config.ts) |
| ccstatusline | One line: model, context length, git branch, git changes | [Settings.ts](https://raw.githubusercontent.com/sirmalloc/ccstatusline/main/src/types/Settings.ts) |
| claude-powerline | Three lines: directory, model, session cost, today; block, version, metrics, context; git | [default config](https://raw.githubusercontent.com/Owloops/claude-powerline/main/.claude-powerline.json) |
| ccusage statusline | One line: model with effort, session/today/block cost, burn rate, context tokens and percent | [guide](https://ccusage.com/guide/statusline) |
| Starship claude-code | One line: `$claude_model$git_branch$claude_context$claude_cost` | [advanced-config](https://starship.rs/advanced-config/) |
| OpenAI Codex CLI | Footer: model with reasoning, directory, thread name; `N% context left`. Cost exists as an item, off by default | [codex config types](https://github.com/openai/codex) |
| Google Gemini CLI | Footer: workspace, git branch, sandbox, model, quota. Context percent off by default | [footerItems.ts](https://raw.githubusercontent.com/google-gemini/gemini-cli/main/packages/cli/src/config/footerItems.ts) |
| Aider | After every response: tokens sent and received, then `Cost: $0.04 message, $0.10 session` | [base_coder.py](https://raw.githubusercontent.com/Aider-AI/aider/main/aider/coders/base_coder.py) |

Tally across the five Claude Code tools: model 5 of 5; context percent 5 of
5; git branch 4 of 5; cost 3 of 5 and explicitly off in claude-hud;
directory 2 of 5; usage windows 2 of 5; effort 1 of 5. Vim mode, PR state,
worktree, agent name and duration: none.

### What their users say

Issue trackers, ranked by comments and reactions:

- **Performance is the top complaint class** for ccstatusline, claude-powerline
  and ccusage: high CPU with many sessions, 1.7 GB resident memory per run
  ([ccusage #2117](https://github.com/ryoppippi/ccusage/issues/2117),
  [ccstatusline #397](https://github.com/sirmalloc/ccstatusline/issues/397),
  [powerline #12](https://github.com/Owloops/claude-powerline/issues/12)).
  R7, R8 and R11 are the answer.
- **Context accounting correctness** is next: double-counting cache reads,
  the wrong denominator, "always 0%"
  ([claude-hud #666](https://github.com/jarrodwatts/claude-hud/issues/666),
  [#905](https://github.com/jarrodwatts/claude-hud/issues/905)). R16 is the
  answer: show the harness's figure.
- **Usage widgets stuck at zero** for accounts without `rate_limits`, and a
  request to hide them ([ccstatusline #598](https://github.com/sirmalloc/ccstatusline/issues/598),
  [claude-hud #883](https://github.com/jarrodwatts/claude-hud/issues/883)).
  Hide when absent, which the first guess does.
- **Threshold colors for context** requested where missing
  ([ccstatusline #363](https://github.com/sirmalloc/ccstatusline/issues/363),
  [powerline #38](https://github.com/Owloops/claude-powerline/issues/38)).
- **Nobody asked for cost to be on by default.**

### Shell prompts, multiplexers and editors

The principles their authors state, which transfer directly:

- **Directory and version-control state are the only always-on items**;
  everything else is conditional on relevance. Starship shows battery only
  below 10%; Pure shows user and host only over SSH; Powerlevel10k shows a
  tool's context only while a command that uses it is being typed
  ([Starship](https://starship.rs/config/), [Pure](https://raw.githubusercontent.com/sindresorhus/pure/main/readme.md),
  [p10k](https://raw.githubusercontent.com/romkatv/powerlevel10k/master/README.md)).
- **Left is most important, right is less.** Powerlevel10k's lean config
  comments say so in those words; VS Code's status bar guidelines put
  workspace-wide items left and contextual ones right
  ([p10k lean](https://raw.githubusercontent.com/romkatv/powerlevel10k/master/config/p10k-lean.zsh),
  [VS Code](https://code.visualstudio.com/api/ux-guidelines/status-bar)).
- **Short text labels, few icons, no custom colors** except as a last
  resort; "informative icons will be shown either way, decorative ones are
  optional" (VS Code, p10k).
- **Horizontal space and speed are first-class.** Pure: "Most prompts are
  cluttered, ugly and slow." Powerlevel10k's lean style exists to save two
  characters per segment.
- **JetBrains:** a status bar widget is for information "relevant enough to
  be always shown"; the examples are file encoding and the VCS branch
  ([SDK docs](https://plugins.jetbrains.com/docs/intellij/status-bar-widgets.html)).

### What the vendors say to watch

Anthropic's [best practices](https://code.claude.com/docs/en/best-practices)
have moved: the old advice to manage the context window aggressively is now
"running out is rare", with `/clear` between tasks still recommended because
"a focused context gets you better answers and costs less", and "/usage is
the first place to look" when a task costs more than it should. The
[costs](https://code.claude.com/docs/en/costs) page says to "configure your
status line to display it continuously". The statusline page names the
intended uses: monitor context, track cost, distinguish several sessions,
keep branch and status visible.

**Bearing on the line:** context used and the five-hour window are what the
vendor says to watch, and distinguishing sessions is a stated use, which is
the project segment's case.

### Patterns

- **Consensus, with zero overlap with the harness's footer:** model with
  effort, context percent with a threshold cue, branch, and usage windows
  when present. That is the first guess.
- **Contested:** cost, which Anthropic says is not a subscriber's bill;
  directory, on in 2 of 5 Claude tools and in Codex and Gemini; one line
  against two.
- **Left out everywhere:** vim mode, PR state and permission mode, which the
  harness shows itself; duration, lines changed, version, session name,
  worktree, agent name, cache statistics, tool activity, all available as
  options and default nowhere.

## Evidence

No study of a one-line terminal status bar exists. What follows is transfer
from adjacent fields: peripheral and glanceable displays, visual perception,
dashboards, alarm fatigue, aviation and automotive head-up displays, feedback
that changes behaviour, and developer attention. Each finding carries its
source; the strength labels are the researcher's. **Strong** means replicated
or regulatory-grade; **moderate** one good study or consistent secondary
sources; **weak** transfer from another domain or inference.

### How many items

- Working memory holds about four chunks, not seven. Cowan's reconsideration
  of Miller found the evidence supports a central capacity of about 4, and
  3 to 5 in young adults. **Strong.**
  [Cowan 2001](https://memory.psych.missouri.edu/assets/doc/articles/2001/cowan-bbs-2001.pdf),
  [Cowan 2010](https://pmc.ncbi.nlm.nih.gov/articles/PMC2864034).
- Real glanceable displays carry 2 to 5 items. A survey of smartwatch faces
  found that range in practice. **Moderate.**
  [Blascheck et al. 2023](https://tingying-he.github.io/assets/publications/papers/Blascheck_2023_Studies.pdf).
- In a dual-task lab study, preferences shifted at a set size of 7 toward
  more memorable glyphs: people wanted mnemonic value over raw speed once the
  set grew. **Moderate**, one study.
  [Matthews et al. 2006](https://www2.eecs.berkeley.edu/Pubs/TechRpts/2006/EECS-2006-173.pdf).

**Bearing on the line:** 3 to 5 segments, counting a segment that needs two
values as two. The first guess has five on pace and six off pace. Project and
branch are both identity and read as one chunk, which keeps the count
honest; the seven-day segment appears only when it is the thing to look at.

### Bar or number

- For part-to-whole at a glance, a bar beats a number. Bar exposure
  thresholds were about 318 ms; a plain `70%` label was slower and 7% less
  accurate. **Strong.** [Blascheck et al. 2023](https://tingying-he.github.io/assets/publications/papers/Blascheck_2023_Studies.pdf),
  [Blascheck et al. 2018](https://www.microsoft.com/en-us/research/uploads/prod/2018/08/GlanceableVis-InfoVis2018.pdf).
- For an exact value, digits beat analog by a wide margin: 3.5 to 4 times
  faster and about ten times fewer errors reading clocks to the minute.
  **Strong.** [Ergonomics 1965](https://informahealthcare.com/doi/abs/10.1080/00140136508930811).
- A hybrid, digits plus an analog trend, beat either alone in NASA work on
  dynamic reading. **Moderate.** [NASA 1975](https://ntrs.nasa.gov/citations/19750011058).
- Encoding accuracy ranks position and length well above color, which is
  good only for category. **Strong.** [Heer and Bostock 2010](https://homes.cs.washington.edu/~jheer/files/2010-MTurk-CHI.pdf).
- Few's dashboard work replaces gauges with bullet graphs because a gauge
  cannot answer "compared to what". **Moderate.** [Few 2007](https://blogs.ischool.berkeley.edu/i247s13/files/2013/02/WhyMostDashboardsFail.pdf).

**Bearing on the line:** the gauge plus percentage for context used is the
hybrid the evidence favors. A bare percentage for the usage windows is right
because the exact number matters there and they are not part-to-whole in the
eye's sense. If the gauge ever carries a threshold marker, it becomes a
bullet graph, which is what Few would want.

### Color

- Parallel visual search holds at 3 to 5 hues and breaks down at 7.
  **Strong.** [Healey 1996](https://www.cs.ubc.ca/sites/default/files/tr/1996/TR-96-10_0.pdf).
- About 8% of men of European descent have red-green deficiency. **Strong.**
  [Birch 2012](https://pubmed.ncbi.nlm.nih.gov/22472762/).
- Aviation regulation requires that warnings, cautions and advisories be
  distinguishable without color, reserves red for warnings and amber for
  cautions, and limits those colors elsewhere so they keep their meaning.
  **Strong as precedent.** [14 CFR 25.1322](https://www.law.cornell.edu/cfr/text/14/25.1322).
- Abrupt onsets capture attention; a hue or luminance change on an existing
  element, on its own, largely did not. **Moderate, contested.**
  [Jonides and Yantis 1988](https://link.springer.com/content/pdf/10.3758/BF03208805.pdf).

**Bearing on the line:** two threshold colors, yellow and red, used only for
thresholds and nowhere else. The number always carries the state, so the
line is correct in a pipe and for a reader who cannot see the hues. And a
color change alone is a weak signal: a segment that *appears* at a threshold,
the seven-day mark or a `compact?` hint, is noticed where a color change is
not.

### Thresholds and fatigue

- In five intensive-care units over a month, 88.8% of annotated arrhythmia
  alarms were false positives, about 52 alarms an hour. **Strong.**
  [Drew et al. 2014](https://pmc.ncbi.nlm.nih.gov/articles/PMC4206416).
- People respond to alarms at about the rate they believe them true, and
  operators disable nuisance alarms. **Strong.**
  [Bliss, Gilson and Deaton 1995](https://stars.library.ucf.edu/scopus1990/1980).
- Google's program-analysis platform removes any analyzer whose "not useful"
  rate exceeds 10%, where not useful is any report a developer did not want
  to see. **Strong.** [Tricorder, ICSE 2015](https://www.cs.umd.edu/class/spring2019/cmsc414/papers/tricorder-building-a-program-analysis-ecosystem.pdf).
- Changing default thresholds to fit the population, plus a delay before
  notifying, gave the largest alarm reductions. **Moderate.**
  [AHRQ PSNet](https://psnet.ahrq.gov/node/33808/psn-pdf).
- Large changes go unnoticed when a transient masks them; attending to the
  object is necessary to see it change. **Strong.**
  [Rensink, O'Regan and Clark 1997](https://www.cs.ubc.ca/~rensink/flicker/abs.97.3a.html).

**Bearing on the line:** a warning that would not change the next action is
a false positive, and a line that produces them is one people learn to
ignore and then turn off. Default thresholds should be set from real use
(phase 2), and a hint that fires on an ordinary turn is wrong even when it is
true. Steady-state values should update quietly; the things that must be
seen should appear, not recolor.

### Clutter and declutter

- FAA guidance defines clutter by its cost, increased processing time or
  error probability, requires a means to declutter, and accepts automatic
  declutter in unusual attitudes that removes everything but what the crew
  needs to recover. **Strong in aviation.**
  [AC 25-11B](https://www.faa.gov/documentLibrary/media/Advisory_Circular/AC_25-11B.pdf).
- Visual information in a display is disruptive if it is not required for
  the current task; what counts as clutter depends on the phase of flight;
  lower salience reduces attention capture. **Strong in aviation, weak
  transfer.** [Prinzel and Risser, NASA 2004](https://ntrs.nasa.gov/api/citations/20040065771/downloads/20040065771.pdf).
- Adding information to a HUD inhibited event detection; the cost shrank
  when the added information was low-lighted. **Moderate.**
  [Wickens and Ververs, FAA 1998](https://www.faa.gov/data_research/research/med_humanfacs/oamtechreports/1990s/1998/9828).
- Few's first pitfall of dashboard design is exceeding a single screen; his
  rule is to include only what is absolutely needed. **Moderate.**
  [Few 2006](https://www.scribd.com/document/370525901/Common-Pitfalls-pdf).

**Bearing on the line:** the one line *is* the declutter mode, and the
full view is the full display. Identity segments, project and branch,
are the candidates for dimming, since they are needed rarely. Later, a line
that shows less while the agent is idle and more while it works would be the
phase-of-flight idea applied.

### Feedback that changes behaviour

- Direct, immediate feedback on energy use saves 5 to 15%; real-time
  feedback saves more than periodic, and bill summaries least. **Moderate,
  consistent.** [Darby 2006](https://www.e3tnw.org/research/energy/downloads/smart-metering-report.pdf),
  [Ehrhardt-Martinez et al. 2010](https://www.aceee.org/sites/default/files/pdfs/e105.pdf).
- In-vehicle eco-driving feedback improved fuel economy 6.6% on average, and
  the effect often faded over time. **Moderate.**
  [UC Davis meta-analysis](https://itspubs.ucdavis.edu/download_pdf.php?id=1992).
- Feedback improves performance on average but worsens it in over a third of
  cases, especially when it draws attention to the self rather than the task.
  **Strong.** [Kluger and DeNisi 1996](https://cris.huji.ac.il/en/publications/the-effects-of-feedback-interventions-on-performance-a-historical/).
- Descriptive-norm feedback produced a boomerang, with low users increasing
  consumption, until an injunctive signal was added. **Strong.**
  [Schultz et al. 2007](https://www.scranton.edu/faculty/nolan/pdfs/social-norms-reprise_perspectives_schultz-et-al2018.pdf).
- A single traffic-light availability indicator, visible peripherally,
  reduced interruptions by 46% across 449 participants. **Moderate.**
  [FlowLight, CHI 2017](https://boyangcs.github.io/CHI17FlowLight.pdf).
- Developers who self-monitored wanted retrospection, not only live numbers.
  **Moderate.** [Meyer et al. 2017](https://www.zora.uzh.ch/server/api/core/bitstreams/f6202968-ef6f-406e-8cec-df836cf77231/content).

**Bearing on the line:** live cost and usage figures will plausibly change
behaviour by single to low double digits, which is principle 9's bet. The
risks are real: a bare running total invites anxiety, a comparison invites a
boomerang, and a score invites gaming (R28). Show distance to a threshold
and pace, not totals and norms. The trend view the developers asked for is
the full view's job.

### Developer attention

- Developers switch tasks about every six minutes and lose minutes
  re-establishing context after an interruption; only 10% of interrupted
  sessions resumed editing within a minute. **Strong.**
  [Meyer et al. 2014](https://www.microsoft.com/en-us/research/publication/software-developers-perceptions-of-productivity/),
  [Parnin and Rugaber 2011](https://sites.cc.gatech.edu/reverse/repository/resumptionstrategies.pdf).
- Of three ways to animate a secondary display, an instantaneous update
  slowed the primary task significantly while fade and ticker did not.
  **Moderate.** [McCrickard et al. 2003](https://people.cs.vt.edu/mccricks/papers/mccs03.pdf).

**Bearing on the line:** nothing on it blinks, animates or moves in steady
state. The harness redraws the line on each update, so smooth change is not
in Luma HUD's hands, which is one more reason to keep values stable and
change only what matters.

### What the evidence does not say

There is no controlled study of status bars in editors or terminals, no
measured ideal item count for a status line, and no direct test of color
thresholds for context or cost. The 3 to 5 figure, the two-color scheme and
the appear-rather-than-recolor rule are inferences from the findings above,
and phase 2's use is the first test of them against this display.

## Three candidates

Each is a different bet. Phase 2 uses each for several days and fills the
Results table. Widths are for a subscriber in a repository on pace; the
gauge glyphs are placeholders until [research-gauge.md](research-gauge.md)
settles them.

### A. Consensus

What the field and the other vendors converge on, including the directory.

```
Opus 4.5 (high) │ ▓▓░░░ 42% │ 5h 37% │ luma-hud │ main*
```

58 columns. Priority order: model and effort, context used, five-hour
window or cost, seven-day window when off pace, project capped at 16,
branch. **Bet:** people running several sessions need to know which one
this is, and nothing else tells them.

### B. Lean

The first guess. Only what informs a decision this hour, for everyone.

```
Opus 4.5 (high) │ ▓▓░░░ 42% │ 5h 37% │ main*
```

47 columns, four segments, three chunks. Priority order as A without
project. **Bet:** the evidence's 3 to 5 item limit is binding, project is
rarely glanced at, and the full view is where identity lives.

### C. Formative

The same as B, with signals that appear when behaviour should change and
stay silent otherwise. A hint beside context at its warning threshold; the
five-hour reset countdown when within the hour; the seven-day mark when off
pace; a cache mark when the prompt cache went cold or missed.

```
Opus 4.5 (high) │ ▓▓▓▓░ 83% compact? │ 5h 71% ↻52m │ 7d 54% ↑ │ main*
```

That is the busy case, 68 columns. The quiet case is identical to B. **Bet:**
appearing beats recoloring (Jonides and Yantis), a hint changes an action
where a color does not, and the line can carry more only when more is
needed. **Risk:** every hint that fires on an ordinary turn is a false
positive, and the 10% rule says the line is then ignored. The thresholds
and the pace margin must come from phase 2's logs, not from guesses.

### What phase 2 measures

For each candidate, over several days: renders within budget (R7); what was
glanced at, from notes kept while using it; what was missed, meaning a decision
taken late that the line could have prompted; what was ignored, meaning a
segment never looked at; and for C, how often each hint fired and whether it
changed anything. `slim.core` is decided by record from that table, and
the chosen catalog rows move from Draft to Provisional.

## Results

Filled by phase 2, one row per candidate per stretch of use.

| Candidate | Dates | Renders within budget | Glanced at | Missed | Ignored | Hints fired, for C | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- |
