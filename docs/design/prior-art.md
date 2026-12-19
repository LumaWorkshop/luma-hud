# Prior Art

**Project:** Luma HUD — Agent Session Observability / Status Line  
**Purpose:** Survey of existing Claude Code status lines and related prompt tools, and what Luma HUD takes from each  
**Status:** Reviewed December 16, 2026  
**Date:** 2026-12-16

## Summary

The Claude Code status-line ecosystem has split into two camps. One camp builds configurable, multi-line heads-up displays with dozens of widgets, a JavaScript runtime, and a setup wizard. The other camp builds single-file scripts that print one line and are configured by editing constants. Nothing in the field occupies the middle: a compiled, single-line tool with a small set of opinionated defaults and a short list of deliberate choices.

That gap is where Luma HUD sits. The design goals this survey measures against are:

| Goal | Meaning for the status line |
| --- | --- |
| Compact | One line by default. Fits in 80 columns without truncation for the default segment set. |
| Readable | Plain glyphs and three-step color thresholds. No Nerd Font requirement, no emoji icons. |
| Fast | Native executable. No launcher resolution, no transcript parsing on the render path, bounded external calls. |
| Reliable | Always exits 0 with a line. Degrades to fewer segments rather than failing. |
| A few good choices | Segments are on or off. No themes, layouts, or per-color options in the first release. |
| Expandable on demand | A temporary multi-line view for understanding a session, which returns to one line by default. |
| Formative | Makes you a better operator, not just a better-informed one. Each segment earns its place by changing a decision. |

The formative goal deserves a sentence more. A status line that reports state is a gauge. Luma HUD should also be a coach: it shows when to compact, when to hand work to an agent, when a context is too polluted to continue, and when a cheaper model or lower effort would do. Over weeks of use a Luma HUD user should spend fewer tokens, delegate more, and waste less of their own time, and the full view should let them see that trend.

The baseline Luma HUD must clearly beat is the minimal Bash and jq status line, described below.

## What the harness provides

Every tool in this survey reads the same input. Claude Code runs the configured command on each interface update, pipes the harness snapshot, a JSON object, to standard input, and renders standard output. The 300 ms debounce, cancellation of superseded runs, and `refreshInterval` setting are described in the language-selection document.

The input already contains most of what a status line needs. Tools that parse the transcript or call the network are reaching for data outside this set.

| Field group | Notable fields | Null or absent |
| --- | --- | --- |
| `model` | `display_name`, `id` | Always present |
| `context_window` | `used_percentage`, `remaining_percentage`, `context_window_size`, `current_usage.*`, `total_input_tokens`, `total_output_tokens` | Percentages may be null early in the session. `current_usage` is null until the first response and after `/compact`. |
| `cost` | `total_cost_usd`, `total_duration_ms`, `total_lines_added`, `total_lines_removed` | Always present |
| `rate_limits` | `five_hour`, `seven_day` (`used_percentage`, `resets_at`), `spend_limit` | Absent for API-key users and before the first response. Each window is dropped once its reset passes. |
| `effort`, `thinking`, `fast_mode` | `effort.level`, `thinking.enabled` | `effort` is model-dependent |
| `workspace` | `current_dir`, `project_dir`, `git_worktree`, `repo.{host,owner,name}` | `git_worktree` and `repo` may be absent |
| `pr`, `worktree`, `agent`, `vim`, `output_style`, `session_name`, `version` | As named | Mostly absent unless active |
| `prompt_cache` | `warm`, `hit_ratio`, `expires_at`, `ttl` | Appears after the first response |
| `exceeds_200k_tokens` | boolean | Always present |

Two facts matter for any status line. Since Claude Code v2.1.336, `used_percentage` is measured against the auto-compact threshold rather than the full window. And `cost.total_cost_usd` is computed by Claude Code at list price, so a status line does not need its own price table.

Rendering constraints from the documentation: `COLUMNS` is set in the environment and should be used instead of `stty`. Lines should be at least 4 columns narrower than the terminal. Multi-line output is supported but the documentation warns that escape codes across multiple lines are more prone to glitches. Output appears only on exit code 0.

Source: [Claude Code status-line documentation][statusline-docs].

## Baseline: the minimal Bash and jq status line

The simplest status line many people write for themselves is a short Bash
script that pipes the harness snapshot through `jq` and prints one uncolored
line: the model, a small context gauge, a percentage, and perhaps token
counts it works out itself. It is the baseline Luma HUD must clearly beat.

What the pattern gets right:

- One line, no icons, no color. It is legible in any terminal.
- It reads values such as the model name and context used from the harness
  rather than computing them.
- A short gauge and abbreviations such as `12.5k` are compact without being
  cryptic.

Where it falls short:

| Problem | Detail |
| --- | --- |
| Several `jq` processes per render | Each refresh forks `cat`, several `jq` invocations, and `echo` pipes. |
| Hand-rolled session accounting | Token counters kept by the script exist because older Claude Code did not expose session totals. The harness now provides `cost` and `context_window` totals directly. |
| Overcounting after compaction | A script that treats any drop in the total as `/clear` adds the full post-compaction total to its running count after `/compact`. |
| Unbounded state files | Counters in files under `/tmp`, never cleaned up, never locked, often with an unsanitized session id in the path. |
| No usage windows, no Git, no cost | The three things most other tools agree are worth a segment. |
| Formatting edge cases | Hand-written number formatting misses suffixes and large values. |

The lesson is not that such scripts are wrong. It is that a status line should render what the harness gives it and keep almost no state of its own.

## Survey

Star counts are from the repository pages as read on December 16, 2026 and will drift.

| Tool | Runtime | Lines | Config surface | Data beyond stdin | Stars | Closest to Luma HUD on |
| --- | --- | --- | --- | --- | --- | --- |
| [claude-hud][claude-hud] | Node 22, plugin | 2 default, more with tools/agents/todos | ~100 keys, `/hud` wizard | Transcript, git, jj, memory | 29.4k | Context and rate-limit thresholds; sandboxing |
| [ccusage statusline][ccusage] | Node or Bun | 1 | A few flags | Local usage logs for daily and block cost | 19.9k | Cost as a first-class segment |
| [ccstatusline][ccstatusline] | Node or Bun, React/Ink TUI | Unlimited | TUI, JSON, themes, Powerline | Transcript, git, `gh`, `glab`, Anthropic HTTPS | 13.8k | Disk caching keyed by `.git` mtimes; launcher timing data |
| [claude-powerline][powerline] | Node 18 | Configurable | 6 themes, 4 styles, 18 segments, web studio | Transcript, git, tmux | 1.2k | Config precedence; `--charset=text`; `NO_COLOR` |
| [Starship `statusline claude-code`][starship-claude] | Rust binary | 1 | `starship.toml` profile and three modules | Git | n/a (Starship itself) | Threshold tables; `command_timeout`; conditional groups |
| [claude-stat][claude-stat] | Node, zero deps | 1 | Edit constants | Transcript for cache-hit %, git | 6 | Effort badge; honest cache-hit formula; 5–20 ms render budget |
| [cc-statusline (Demwunz)][demwunz] | Rust binary | 1 | TOML, 8 format keys | `~/.claude` scan, transcript for daily cost, git | 3 | Native binary; context bar broken down by overhead category |
| [cc-statusline (rileychh)][rileychh] | Go binary | 1 | Edit a segment slice | Git, `gh` | 3 | Segment-as-function design; reset countdown under one hour |
| [S1d18/claude-statusline][s1d18] | Python 3.8 | 1 | Edit price table | Transcript for token totals | 0 | Never-crash fallback line; percent *left* rather than used |
| [Official documentation examples][statusline-docs] | Bash, Python, Node | 1–2 | None | Git | n/a | The 5-second git cache keyed by session id |

### claude-hud

The reference point for the maximal approach. Two lines by default, with model, project, branch, context bar, and rate-limit bar. Optional lines for tools, agents, and todos. Roughly a hundred configuration keys across display toggles, thresholds, colors, element order, merge groups, and localization.

Architecture is notable for its security stance: each render launches a collector process, then a Node process under `--permission` with an import fence that blocks child processes and network from the rendering logic. That is a real cost on every repaint, and the README makes no performance claims.

Worth borrowing:

- Default thresholds of 70% warning and 85% critical for context, 75% and 90% for usage.
- Every optional widget off by default. Its defaults are model, project, context, usage.
- Config validation that drops unknown keys and falls back to defaults silently.
- An environment kill switch for debugging the status line itself.

Worth rejecting for Luma HUD:

- Node runtime and per-render child processes.
- Transcript parsing for data stdin already provides.
- Multi-line default and the `--extra-cmd` hook, which runs arbitrary shell on every refresh.
- The configuration surface. Localization, element ordering, merge groups, and per-element colors are the kitchen sink.

### ccusage statusline

One line, cost-centric:

```
🤖 Sonnet 4 (high) | 💰 $1.23 session / $0.06 today / $0.06 block (1h 0m left) | 🔥 $0.02/hr | 🧠 50,000 (25%)
```

Its design choices on cost are mature. The `--cost-source auto` default prefers the harness's `total_cost_usd` and falls back to its own calculation. Offline pricing is the default "for instant response times without network dependencies." Telemetry runs in a detached process so the status line never waits for it.

Its weakness for Luma HUD's goals is the launcher. `npx -y ccusage statusline` resolves a package on each render, and daily and block costs require reading local usage logs. Both are outside the stdin contract.

Worth borrowing: showing effort in parentheses after the model, and the principle that cost comes from the harness first.

### ccstatusline and claude-powerline

Both are configurable Node tools with themes, Powerline separators, and many segments. They are the two most-starred alternatives to claude-hud and share its trade-offs.

ccstatusline's README contains the most useful performance data in the field. It measured launcher overhead on a warm cache, median of five runs:

| Command form | Median |
| --- | --- |
| `npx ccstatusline@latest` | 1082 ms |
| `bunx ccstatusline@latest` | 633 ms |
| `bunx ccstatusline@2.2.27` (pinned) | 202 ms |
| Global install, `ccstatusline` | avoids resolution |

That is the cost of a JavaScript launcher before any rendering happens. It confirms the Go decision. ccstatusline also caches git output on disk keyed by `.git/HEAD` and `.git/index` modification times, bounds git commands at 5 seconds, and renders stale PR/CI data while refreshing in the background. Those three patterns are worth adopting.

claude-powerline contributes two cheap, standards-based ideas: override precedence of flags over environment over file over defaults, and honoring `NO_COLOR` and `FORCE_COLOR`. Its `--charset=text` mode shows that a no-Nerd-Font fallback is almost free to build. Its `autoWrap` default is the opposite of Luma HUD's intent: wrapping makes line count unpredictable, and truncation by priority is the better response to a narrow terminal.

### Starship's Claude Code mode

Starship, the Rust shell prompt, ships a native status-line mode:

```json
{ "statusLine": { "type": "command", "command": "starship statusline claude-code" } }
```

The default profile is `$claude_model$git_branch$claude_context$claude_cost`. The context module renders a gauge with `gauge_width` defaulting to 5 cells using `█`, `▒`, and `░`. Both context and cost modules use ordered threshold tables, each entry carrying `threshold`, `style`, and `hidden`:

```toml
[[claude_cost.display]]
threshold = 0.0
hidden = true

[[claude_cost.display]]
threshold = 1.0
style = "bold yellow"

[[claude_cost.display]]
threshold = 5.0
style = "bold red"
```

The module uses the style from the highest matching threshold, and `hidden = true` below a floor keeps the line short when a value is uninteresting. This is the single most transferable idea in the survey. It replaces separate warning and critical settings, color settings, and show/hide toggles with one small table per metric.

Starship also sets a global `command_timeout` of 500 ms and `scan_timeout` of 30 ms for everything it shells out to, and its format strings support a conditional group `( ... )` that renders nothing if every variable inside is empty.

Starship is the strongest argument *against* building Luma HUD at all: a user who already runs Starship gets a fast, single-line, threshold-driven status line for free. Luma HUD's answer must be that it covers the agent-specific segments Starship does not (rate limits, effort, subagent activity, work items, verification state) and offers the on-demand full view.

It is also a possible foundation rather than a rival. Starship's `custom` modules run a command and render its output, so Luma HUD could ship as a Starship profile plus a program that supplies the missing segments. The cost is a dependency: Starship must be installed and kept in step, and the line's layout lives in Starship's configuration. The option is open and recorded in ADR-0001 and the requirements' open questions.

### The compact one-liners

claude-stat, the two cc-statusline projects, and S1d18/claude-statusline are each a single file under a few hundred lines. Individually they have single-digit star counts. Collectively they reveal the conventions that independent authors converge on:

| Convention | Observed |
| --- | --- |
| Separator | A single glyph with spaces: `│`, `┃`, `|`, or `·` |
| Bar glyphs | `█` filled, `░` empty, 6 to 10 cells. `▓` for a secondary category. |
| Color steps | Green, yellow, red for context pressure. Thresholds cluster around 50–70% and 80–90%. |
| Abbreviations | `284k`, `1.0M`, `12.2k`. Durations as `2h37m` or `1h 30m`. Cost as `$0.91`. |
| Rate limits | `5h` and `7d` labels with percent, from stdin only. Hidden when absent. |
| Empty segments | Omitted rather than shown as placeholders. |

Distinctive ideas from this group:

- **Segments as functions** (rileychh). Each segment is a function from the input to a string, returning empty to hide. The render is a join over a slice. This is the right shape for a Go implementation.
- **Reset countdown under one hour** (rileychh). Rate limits show percent used normally, but switch to remaining capacity plus a countdown when a reset is imminent: `39% for 52m`.
- **Never crash the footer** (S1d18). Any error path still prints a minimal line with the model name.
- **Context bar by category** (Demwunz). The bar colors overhead from system prompt, skills, plugins, and MCP separately from conversation tokens. Interesting, but it requires scanning `~/.claude` on every render, and the catalog document lists it as a candidate rather than a default.
- **Percent left vs. percent used** (S1d18). The only tool to show remaining rather than used. Used is the convention everywhere else, including the harness's documentation examples, so Luma HUD should show used.
- **Explicit render budget** (claude-stat). "Typical render is 5–20 ms." Luma HUD should publish a comparable number and test against it.

### Signals aimed at behavior

Almost every segment in the field reports state. Three come closer to shaping behavior, and they are the only prior art for the formative goal:

| Signal | Tool | What it teaches |
| --- | --- | --- |
| Burn rate in dollars per hour, colored by tokens per minute | ccusage | Whether the current working style is sustainable within a 5-hour block |
| Cache-hit percentage with cache writes in the denominator | claude-stat | That changing the system prompt, tools, or skills mid-session throws away the cache |
| Context bar split into system prompt, skills, plugins, MCP, and conversation | Demwunz cc-statusline | Why context is full, and therefore what to remove |

None of them track a trend across sessions, suggest an action, or show how often work was delegated to agents. That absence is a larger gap than the single-line format, and the formative segments in the data catalog should be designed against it.

### To study

Added on December 18, 2026, to study later. None is surveyed above yet.

| Status | Tool | Read so far |
| --- | --- | --- |
| Read in part, 2026-12-18 | [lumira][lumira] | How it knows the auto-compact window, in `src/auto-compact.ts`: tokens over `used_percentage` as a range, the same as Luma HUD, but only from 50% used; below that, `CLAUDE_CODE_AUTO_COMPACT_WINDOW`, written with a `k` or `m` suffix, at least 100K and no more than the model's window; then a fixed 84%. A 33K buffer, marked in its code as inferred, and a 200K window measured compacting at 166,177 tokens. Its percent is against the model's full window |
| Not reviewed | [erwint/claude-code-statusline][erwint] | |
| Not reviewed | [cangokturk/claude-statusline][cangokturk] | |
| Not reviewed | [claudia-statusline][claudia] | |
| Not reviewed | [claude-statusline-hud][thewhey] | |
| Not reviewed | [tsalkin/claude-code-statusline][tsalkin] | |

## Patterns Luma HUD adopts

| Pattern | Source | Luma HUD decision |
| --- | --- | --- |
| Read everything from stdin first | All one-liners, claude-hud | No transcript parsing in the first release. |
| Segment as function returning empty to hide | rileychh, Starship `( )` groups | Core rendering model. Order is priority order for truncation. |
| Threshold table per metric | Starship | One ordered `{threshold, style, hidden}` list for context, each rate limit, and cost. |
| Bounded external calls | Starship `command_timeout`, ccstatusline 5 s git timeout | Git calls run under a context deadline well under the 300 ms debounce. |
| Git cache keyed by `.git` mtimes | ccstatusline, official docs | One small cache file per session. Removed when stale. |
| Cost from the harness | ccusage, S1d18 | `cost.total_cost_usd` only. No price table. |
| Effort after model | ccusage, claude-stat, rileychh | `Opus (high)` or a two-letter badge. |
| Reset countdown under one hour | rileychh | Adopt. |
| Default-off optional segments | claude-hud, Starship | Shown by default: model, context, rate limits, git branch. Everything else opt-in. |
| `NO_COLOR` and a plain-text charset | claude-powerline | Adopt both. |
| Always exit 0 with a line | S1d18 | Adopt. Fallback is the model name alone. |
| Truncate by `COLUMNS - 4`, never wrap | Official docs, against claude-powerline | Adopt. |
| Environment kill switch | claude-hud | Adopt for debugging. |

## Patterns Luma HUD rejects

| Pattern | Seen in | Reason |
| --- | --- | --- |
| JavaScript runtime or launcher | claude-hud, ccusage, ccstatusline, claude-powerline, claude-stat | 200 ms to 1 s of launcher overhead per repaint, measured by ccstatusline itself. |
| Multi-line default | claude-hud, ccstatusline | Takes space from the conversation on every turn. |
| Themes, Powerline fonts, per-element colors | ccstatusline, claude-powerline | Configuration surface without a readability gain. |
| Emoji icons per segment | ccusage, S1d18, official docs | Two-column glyphs, inconsistent rendering, and they compete with the data. |
| Network calls on the render path | ccstatusline | Deadlines, proxies, and backoff for a status line. |
| Transcript or `~/.claude` scanning per render | claude-hud, claude-stat, Demwunz, S1d18 | Data the harness already supplies, or data that belongs in a full view. |
| Own session accounting in temp files | Minimal Bash and jq scripts | Harness totals supersede it, and the accounting overcounted after compaction. |
| Arbitrary shell hooks | claude-hud `--extra-cmd` | Security surface, and slow. |

## The full view

No surveyed tool offers what Luma HUD intends: a single line by default, with a temporary multi-line view that a user can summon for a short period and that collapses on its own.

The closest analogs are partial:

- claude-hud's `/hud` wizard previews configuration changes with undo, but the change is permanent until undone.
- ccstatusline supports multiple lines, but as a persistent layout.
- The data catalog in this repository lists far more than one line can hold, which is the motivation.

The status-line command receives no keyboard input, so expansion has to be triggered out of band. Two mechanisms fit the harness's execution model:

1. A companion command, for example `luma expand 60s`, writes a small state file keyed by session id. The renderer reads it on each run and emits the expanded layout until the deadline passes, then deletes the file. Because the harness only re-runs the command on events or on `refreshInterval`, the collapse happens at the next update after expiry, which is acceptable.
2. A Claude Code skill or slash command that runs the companion command, so expansion is available from inside the session without leaving the prompt.

The harness documentation's caution about escape codes in multi-line output argues for keeping the full view mostly plain text with color only on the first line.

This is recorded as a direction, not a decision. The first release ships the single line.

## Open questions

- Whether a Starship user is a Luma HUD user. If Starship's three Claude modules cover someone's needs, Luma HUD should not try to win them over on the status line alone.
- Whether rate limits belong in `slim.core`. They are absent for API-key users, so the default line differs by account type.
- Whether a small TOML file or a handful of command-line flags is the right configuration surface for a tool with only a few choices.

## References

- [Claude Code status-line documentation][statusline-docs]
- [jarrodwatts/claude-hud][claude-hud]
- [ccusage statusline guide][ccusage]
- [sirmalloc/ccstatusline][ccstatusline]
- [Owloops/claude-powerline][powerline]
- [Starship advanced configuration, Claude Code section][starship-claude]
- [Starship configuration reference][starship-config]
- [waelmas/claude-stat][claude-stat]
- [Demwunz/cc-statusline][demwunz]
- [rileychh/cc-statusline][rileychh]
- [S1d18/claude-statusline][s1d18]

[statusline-docs]: https://code.claude.com/docs/en/statusline
[claude-hud]: https://github.com/jarrodwatts/claude-hud
[ccusage]: https://ccusage.com/guide/statusline
[ccstatusline]: https://github.com/sirmalloc/ccstatusline
[powerline]: https://github.com/Owloops/claude-powerline
[starship-claude]: https://starship.rs/advanced-config/
[starship-config]: https://starship.rs/config/
[claude-stat]: https://github.com/waelmas/claude-stat
[demwunz]: https://github.com/demwunz/cc-statusline
[rileychh]: https://github.com/rileychh/cc-statusline
[s1d18]: https://github.com/S1d18/claude-statusline
[lumira]: https://github.com/cativo23/lumira
[erwint]: https://github.com/erwint/claude-code-statusline
[cangokturk]: https://github.com/cangokturk/claude-statusline
[claudia]: https://github.com/hagan/claudia-statusline
[thewhey]: https://github.com/Thewhey-Brian/claude-statusline-hud
[tsalkin]: https://github.com/tsalkin/claude-code-statusline
