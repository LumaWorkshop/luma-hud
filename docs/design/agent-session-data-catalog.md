# Agent Session Data Catalog

Everything we could display.

## Claude Code status line and session observability

Reference inventory, reviewed December 16, 2026.

Claude Code's custom status line can display session data supplied to a local command as JSON, as well as data collected independently from Git, hooks, telemetry, task trackers, operating-system utilities and Luma integrations. This document is a catalog of possible information, not a recommendation to show it all at once.

Every row has two priorities, one for slim views and one for full views. The first-pass guesses were cleared on December 17, 2026, so that each priority is set by research; rows not yet researched are **Undetermined**. Each table is followed by **Why these ratings**: for every rated row, what you would miss without it: the decision it helps with or the mistake it prevents, or, for a low rating, why nothing is missed. Then the research it came from. A description of what the row is does not count as a reason. A rating without a reason is not set.

Research flows both ways between this catalog and each view's
`research.md` in [views/](views/README.md). Whichever is newer and better
founded updates the other: when a view's research sets or corrects a
rating, the row here is updated and cites that research; when a rating
here is set first, the views that consider the row are updated. Each
change cites its source and date.

## Data sources and priorities

| Source | Meaning |
| --- | --- |
| Native | Directly available in Claude Code's status-line JSON input |
| Hooks | Capture lifecycle events and maintain session-scoped state |
| OTel | Claude Code's optional OpenTelemetry metrics, logs and traces |
| Git | Read from the current repository using Git |
| Configuration | Read supported settings, CLI options or environment metadata |
| Task tracker | Luma or an external work-management system |
| Integration | Test runner, CI, source host, orchestration service or another system |
| Calculated | Derived from observations; may require historical samples |
| OS | Host, process or terminal information |
| Transcript | Local session history; treat parsing as version-sensitive |

**Slim** is how important a row is for slim views, such as `slim.core`; **Full** is how important it is for full views. The catalog tracks importance only, not which view a row goes in: that is decided when a full view is designed, from the rows rated highly for full views. **Undetermined** = not yet researched; the default for every row. **Excluded** = deliberately never shown: worthless here, or already shown by the harness, or against a rule such as "used, never remaining". **Low** = may have some value, perhaps interesting, but not worth a decision. **Essential** = normally visible; **High** = useful in everyday or parallel workflows; **Medium** = optional detail; **Conditional** = show when relevant. These are display priorities, not implementation priorities.

**Status** says how settled a row's priority is, with the glossary's vocabulary. **Draft** = a guess from reading the documentation, awaiting the maintainer's review; not yet researched, measured or tried in a HUD. **Provisional** = in use, on trial, cheap to change. **Stable** = settled; other things depend on it. Only the maintainer moves a row to Provisional or Stable. Every row is Draft today, and every priority Undetermined.

## 1. Project, workspace and Git

References: [Status-line fields][native], [Git status][git-status], [Git worktrees][git-worktree], [Git diff][git-diff].

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Project/repository | Undetermined | Undetermined | Draft | Native / Git | `workspace.project_dir`; `workspace.repo.name` |
| Repository host | Undetermined | Undetermined | Draft | Native | `workspace.repo.host` |
| Repository owner/namespace | Undetermined | Undetermined | Draft | Native | `workspace.repo.owner` |
| Current working directory | Undetermined | Undetermined | Draft | Native | `workspace.current_dir` (preferred); `cwd` |
| Launch/project directory | Undetermined | Undetermined | Draft | Native | `workspace.project_dir` |
| Additional accessible directories | Undetermined | Undetermined | Draft | Native | `workspace.added_dirs`; count or names |
| Git branch | High | Essential | Draft | Git / Native | `git branch --show-current`; native `worktree.branch` only in applicable worktree sessions |
| Worktree | Undetermined | Undetermined | Draft | Native / Git | `workspace.git_worktree`; `worktree.name` |
| Worktree path | Undetermined | Undetermined | Draft | Native / Git | `worktree.path`; Git worktree list |
| Worktree branch | Undetermined | Undetermined | Draft | Native / Git | `worktree.branch` |
| Original directory before worktree | Undetermined | Undetermined | Draft | Native | `worktree.original_cwd` |
| Original branch before worktree | Undetermined | Undetermined | Draft | Native | `worktree.original_branch` |
| Clean/dirty repository | High | High | Draft | Git | Porcelain status |
| Uncommitted files | Low | High | Draft | Git | Count distinct changed paths |
| Staged changes | Undetermined | Undetermined | Draft | Git | Staged file count |
| Unstaged changes | Undetermined | Undetermined | Draft | Git | Modified file count |
| Untracked files | Undetermined | Undetermined | Draft | Git | Untracked file count |
| Merge conflicts | Undetermined | Undetermined | Draft | Git | Unmerged paths |
| Ahead/behind upstream | Low | High | Draft | Git | Upstream divergence; last fetched state |
| Upstream branch | Undetermined | Undetermined | Draft | Git | Tracking branch |
| Commit SHA | Undetermined | Undetermined | Draft | Git | Short HEAD hash |
| Detached HEAD | Conditional | Conditional | Draft | Git | Detect branch absence and valid HEAD |
| Last commit | Undetermined | Undetermined | Draft | Git | Subject, age, author |
| Stashes | Low | Medium | Draft | Git | Stash count |
| Remote synchronization | Undetermined | Undetermined | Draft | Git / Calculated | Last fetch or push observation; do not imply live remote status |
| Merge/rebase/cherry-pick in progress | Undetermined | Undetermined | Draft | Git | Repository operation state |
| Lines added/removed | Undetermined | Undetermined | Draft | Native / Git | `cost.total_lines_added`, `cost.total_lines_removed`; separately label Git diff counts |
| Files changed in session | Undetermined | Undetermined | Draft | Hooks / OTel | Track unique edit paths; not equivalent to dirty file count |
| Current diff size | Undetermined | Undetermined | Draft | Git | Staged/unstaged additions and deletions |
| Commits and PRs created | Undetermined | Undetermined | Draft | OTel / Git / Integration | Session counters or explicit tool results |

**Why these ratings.** Draft, set 2026-12-17; only rated rows are listed.

- **Git branch** (slim High, full Essential): Without it, you or an agent can work and commit on the wrong branch, and with several agents in parallel you lose track of which is where; you find out when the pull request is wrong. Sources: [views/slim.core](views/slim.core/README.md) research, *The branch segment*; [research-lines.md](research-lines.md).
- **Clean/dirty repository** (slim High, full High): Without it, you switch branches, start a new task or hand work to an agent with uncommitted changes lying around, and they get tangled with the next change or lost. Source: [views/slim.core](views/slim.core/README.md) research, *What it shows*.
- **Uncommitted files** (slim Low, full High): In a full view, it tells you how big the pending change is before you start something new or ask for a commit. At a glance the `*` already prompts the decision; the count adds nothing there. Source: [research-lines.md](research-lines.md), the `full.git` view.
- **Ahead/behind upstream** (slim Low, full High): Without it, you work on a stale base and meet conflicts late, or forget to push. Low in slim views because it is only as fresh as the last fetch, which Luma HUD never does (R10), so a glance could mislead. Sources: [views/slim.core](views/slim.core/README.md) research; [research-lines.md](research-lines.md).
- **Detached HEAD** (slim Conditional, full Conditional): Without it, you or an agent commit on a detached HEAD and the work is orphaned when you switch away. Shown only when it happens. Source: [views/slim.core](views/slim.core/README.md) research, *Detached HEAD*.
- **Stashes** (slim Low, full Medium): Without it, stashed work is forgotten and eventually lost. It rarely changes a decision mid-session, so it belongs in `full.git`. Source: the `full.git` sketch in research-segment.md.

## 2. Model, runtime and session identity

References: [Status-line fields][native], [Claude Code settings][settings], [Hooks][hooks], [Monitoring][otel].

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Model and version | Essential | Essential | Draft | Native | `model.display_name`, `model.id` |
| Reasoning effort | Essential | Essential | Draft | Native | `effort.level`; session setting, not necessarily a subagent's effort |
| Extended thinking enabled | Undetermined | Undetermined | Draft | Native | `thinking.enabled` |
| Fast mode enabled | Undetermined | Undetermined | Draft | Native | `fast_mode` |
| Session name/ID | Undetermined | Undetermined | Draft | Native | `session_name`, `session_id`; display short ID if name absent |
| Prompt/turn identifier | Undetermined | Undetermined | Draft | Native | `prompt_id` |
| Claude Code version | Undetermined | Undetermined | Draft | Native | `version`; distinct from model version |
| Output style | Undetermined | Undetermined | Draft | Native | `output_style.name` |
| Vim mode | Excluded | Excluded | Draft | Native | `vim.mode` |
| Main configured agent/persona | Undetermined | Undetermined | Draft | Native | `agent.name`; not the list of active subagents |
| Transcript location | Undetermined | Undetermined | Draft | Native | `transcript_path`; optionally a local link |
| Session duration | Undetermined | Undetermined | Draft | Native | `cost.total_duration_ms`; runtime accumulated across resumes |
| API duration | Undetermined | Undetermined | Draft | Native | `cost.total_api_duration_ms` |
| Session start/resume time | Undetermined | Undetermined | Draft | Hooks | `SessionStart` timestamp; track current run separately |
| Time since last user input | Undetermined | Undetermined | Draft | Hooks / Calculated | Last `UserPromptSubmit` |
| Current turn elapsed time | Undetermined | Undetermined | Draft | Hooks / Calculated | Turn start to current time or terminal event |
| Active vs idle time | Undetermined | Undetermined | Draft | OTel / Calculated | Active-time telemetry or observed lifecycle intervals |
| Last activity time | Undetermined | Undetermined | Draft | Hooks / Calculated | Latest relevant event; useful for stalled sessions |
| Session origin / start reason | Undetermined | Undetermined | Draft | Hooks | `SessionStart` source |
| Model switches | Undetermined | Undetermined | Draft | Hooks | `PostModelSwitch` count and latest transition |
| Account/profile | Undetermined | Undetermined | Draft | Configuration / Integration | Configured identity label; not a native status-line field |
| Authentication/provider | Undetermined | Undetermined | Draft | Configuration / OTel | Subscription vs API/cloud provider; never expose credentials |
| Organization/team | Undetermined | Undetermined | Draft | Configuration / OTel | Approved non-secret metadata |
| Permission mode | Excluded | Excluded | Draft | Hooks / OTel | Hook input where supplied; permission-mode change telemetry |
| Sandbox or isolation policy | Undetermined | Undetermined | Draft | Configuration / Integration | Configured sandbox, remote or container mode; distinguish configured from enforced |

**Why these ratings.** Draft, set 2026-12-17; only rated rows are listed.

- **Model and version** (slim Essential, full Essential): Without it, you use the wrong model for the job: a large model on a trivial task wastes tokens and money, and a small one on a hard task produces work you redo. Sources: [views/slim.core](views/slim.core/README.md) mockup; [research-hud.md](research-hud.md).
- **Reasoning effort** (slim Essential, full Essential): Without it, effort left at max for a simple edit burns tokens and time, and effort left low for hard reasoning gives shallow work. Hidden when unknown. Source: [views/slim.core](views/slim.core/README.md) mockup.
- **Vim mode** (slim Excluded, full Excluded): Nothing is missed: the harness already shows it. Source: [research-hud.md](research-hud.md).
- **Permission mode** (slim Excluded, full Excluded): Nothing is missed: the harness already shows it. Source: [research-hud.md](research-hud.md).

## 3. Context, tokens and compaction

References: [Context window fields][context], [Hooks][hooks], [Monitoring][otel], [How Claude Code works][how].

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Context percentage | Essential | Essential | Draft | Native | `context_window.used_percentage` |
| Context remaining percentage | Excluded | Excluded | Draft | Native | `context_window.remaining_percentage` |
| Context capacity | Undetermined | High | Draft | Native | `context_window.context_window_size` |
| Context input tokens | Undetermined | Undetermined | Draft | Native | `context_window.total_input_tokens` |
| Context output tokens | Undetermined | Undetermined | Draft | Native | `context_window.total_output_tokens` |
| Latest uncached input tokens | Undetermined | Undetermined | Draft | Native | `context_window.current_usage.input_tokens` |
| Latest output tokens | Undetermined | Undetermined | Draft | Native | `context_window.current_usage.output_tokens` |
| Latest cache-write tokens | Undetermined | Undetermined | Draft | Native | `context_window.current_usage.cache_creation_input_tokens` |
| Latest cache-read tokens | Undetermined | Undetermined | Draft | Native | `context_window.current_usage.cache_read_input_tokens` |
| Above 200k-token threshold | Undetermined | Undetermined | Draft | Native | `exceeds_200k_tokens`; fixed threshold, not proof of fullness |
| Full-window utilization | Undetermined | Undetermined | Draft | Calculated | Input tokens divided by model context capacity; distinguish from native percentage |
| Context growth per turn | Undetermined | Undetermined | Draft | Calculated | Compare consecutive harness snapshots, accounting for compaction |
| Estimated turns to compaction | Undetermined | Undetermined | Draft | Calculated | Extrapolation only; highly workload dependent |
| Compaction count | Undetermined | Undetermined | Draft | Hooks / OTel | Count completed `PostCompact` events |
| Compaction in progress | Undetermined | Undetermined | Draft | Hooks | `PreCompact` to `PostCompact`; handle interruptions |
| Last compaction time and trigger | Undetermined | Undetermined | Draft | Hooks / OTel | Compact event timestamps and trigger metadata |
| Context reclaimed | Undetermined | Undetermined | Draft | Calculated | Compare comparable pre/post-compaction observations |
| Total session input/output tokens | Undetermined | Undetermined | Draft | OTel / Transcript | Aggregate usage across requests; not native context totals |
| Per-model token consumption | Undetermined | Undetermined | Draft | OTel | Token metrics grouped by model |
| Token generation speed | Undetermined | Undetermined | Draft | Calculated / OTel | Output token delta / measured generation interval; request-average proxy otherwise |
| Context composition | Low | High | Draft | Integration | Optional explicit context inspection; not a native status-line breakdown |

**Why these ratings.** Draft, set 2026-12-17; only rated rows are listed.

- **Context percentage** (slim Essential, full Essential): Without it, you do not see when a session has grown past the point where the model works well, which comes well before compaction, so you keep going when you should reset and start fresh. Nor do you see how much context is gone before the first task, which tells you the setup is bloated. Compaction is the late, costly fallback, not what this is for. Sources: [views/slim.core](views/slim.core/README.md) research, *What context used is for*.
- **Context remaining percentage** (slim Excluded, full Excluded): Nothing is missed: it is context used, inverted, and showing both invites misreading. Luma HUD says used, never remaining; the [glossary](../glossary.md).
- **Context capacity** (slim Undetermined, full High): Without it, 42% means very different things in a 200k window and a 1M one, and you misjudge how much room is left. Source: the `full.overview` sketch in research-segment.md.
- **Context composition** (slim Low, full High): Without it, you can see context is full but not why: a huge tool result, too many skills or MCP servers, a long file. You cannot fix what you cannot see. Too detailed for a glance, so `full.context`. Source: [research-lines.md](research-lines.md), the `full.context` view.

Native context percentages can be relative to the auto-compaction boundary rather than the entire model window in newer versions. Preserve that semantic distinction. The latest request's token counts are not cumulative session consumption.

## 4. Subscription usage, budgets, cost and performance

References: [Status-line fields][native], [Rate limit example][rate], [Spend limits][spend], [Monitoring][otel].

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| 5-hour usage | Essential | Essential | Draft | Native | `rate_limits.five_hour.used_percentage` |
| 7-day usage | Conditional | High | Draft | Native | `rate_limits.seven_day.used_percentage` |
| Usage reset countdowns | Undetermined | Undetermined | Draft | Native / Calculated | `rate_limits.five_hour.resets_at`, `rate_limits.seven_day.resets_at` minus current time |
| Absolute reset times | Undetermined | High | Draft | Native | Same reset timestamps, formatted in local time |
| Remaining subscription allowance | Excluded | Excluded | Draft | Calculated | 100 minus each available used percentage |
| Usage burn rate | Undetermined | Undetermined | Draft | Calculated | Percentage-point change per hour, sampled within same window |
| Projected limit exhaustion | Undetermined | Undetermined | Draft | Calculated | Estimate from recent positive burn rate; not an entitlement forecast |
| Usage pace vs reset | Undetermined | Undetermined | Draft | Calculated | Compare remaining allowance and time; avoid assuming uniform quota consumption |
| Rate-limit warning/error | Undetermined | Undetermined | Draft | Hooks / OTel | `StopFailure` or API error telemetry; distinguish rate limits from other errors |
| Gateway spend usage | Undetermined | Undetermined | Draft | Native | `rate_limits.spend_limit.used_percentage` |
| Gateway spend reset | Undetermined | Undetermined | Draft | Native | `rate_limits.spend_limit.resets_at` |
| Gateway estimated USD spend | Undetermined | Undetermined | Draft | Native | `rate_limits.spend_limit.used_usd` |
| Gateway USD limit | Undetermined | Undetermined | Draft | Native | `rate_limits.spend_limit.limit_usd` |
| Gateway budget period | Undetermined | Undetermined | Draft | Native | `rate_limits.spend_limit.period` |
| Estimated API cost | Conditional | High | Draft | Native | `cost.total_cost_usd`; list-price-style estimate unless pricing overridden; not subscription billing |
| Estimated remaining gateway budget | Undetermined | Undetermined | Draft | Calculated | Limit minus spend when both exist |
| Cost by model | Undetermined | Undetermined | Draft | OTel | Model-attributed cost counters |
| Cost per task / turn | Undetermined | Undetermined | Draft | Calculated / Integration | Attribute measured usage to a work item or turn |
| Average request latency | Undetermined | Undetermined | Draft | OTel / Calculated | API request durations; report sampling window |
| Time to first token | Undetermined | Undetermined | Draft | OTel / Integration | Only where measured by tracing/provider instrumentation |
| API retries / failed requests | Undetermined | Undetermined | Draft | OTel / Hooks | API error and retry-exhaustion events |
| Multi-session account usage | Undetermined | Undetermined | Draft | Calculated / Integration | Shared quota observations; do not sum identical percentages |

**Why these ratings.** Draft, set 2026-12-17; only rated rows are listed.

- **5-hour usage** (slim Essential, full Essential): Without it, you hit the limit mid-task and are locked out until the window resets. Seen in time, you slow down, switch to a cheaper model, or hand work off first. Source: [views/slim.core](views/slim.core/README.md) mockup and research.
- **7-day usage** (slim Conditional, full High): Without it, you spend the week early and lose days at the end of it. In slim views only when off pace, because when the week is on track there is nothing to do. Sources: [research-hud.md](research-hud.md); [views/slim.core](views/slim.core/README.md) mockup, candidates.
- **Absolute reset times** (slim Undetermined, full High): Without it, you cannot plan around a limit: whether to wait for the reset or switch to other work. Source: the `full.overview` sketch in research-segment.md.
- **Remaining subscription allowance** (slim Excluded, full Excluded): Nothing is missed: it is the usage windows, inverted. Luma HUD says used, never remaining; the [glossary](../glossary.md).
- **Estimated API cost** (slim Conditional, full High): On an API-key account, without it spend accumulates unnoticed, and a runaway session costs real money before you look. Never shown to subscribers: their figure is not their bill, and would mislead. Sources: [views/slim.core](views/slim.core/README.md) mockup; [research-hud.md](research-hud.md).

Usage windows may not be supplied for every account/provider; an expired window can disappear until new data arrives. The spend-limit fields are gateway-specific, with some dollar amounts arriving less frequently.

## 5. Prompt cache

References: [Prompt-cache fields][cache], [Miss causes][miss], [Monitoring][otel].

All paths below have prefix `prompt_cache.`. This native object covers the main conversation, not every subagent. It becomes available after an API response on supported Claude Code versions.

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Prompt-cache hit rate | Undetermined | Undetermined | Draft | Native | `hit_ratio`; ratio of cached input tokens, not percentage of requests |
| Cache warmth | Undetermined | Undetermined | Draft | Native | `warm` |
| Caching observed | Undetermined | Undetermined | Draft | Native | `caching_observed` |
| Cache lifetime/TTL | Undetermined | Undetermined | Draft | Native | `ttl` |
| Cache expiration | Undetermined | Undetermined | Draft | Native | `expires_at` |
| Cache expiration countdown | Undetermined | Undetermined | Draft | Native / Calculated | Expiration timestamp minus now |
| Main conversation request count | Undetermined | Undetermined | Draft | Native | `requests` |
| Cache misses | Undetermined | Undetermined | Draft | Native | `misses` |
| Expected cache rebuilds | Undetermined | Undetermined | Draft | Native | `expected_rebuilds` |
| Total cache-write tokens | Undetermined | Undetermined | Draft | Native | `cache_write_tokens` |
| Tokens recached after misses | Undetermined | Undetermined | Draft | Native | `miss_recache_tokens` |
| Last cache miss time | Undetermined | Undetermined | Draft | Native | `last_miss_at` |
| Last likely miss cause | Undetermined | Undetermined | Draft | Native | `last_miss_cause.causes` |
| Tools added/removed at last miss | Undetermined | Undetermined | Draft | Native | `last_miss_cause.tools_added`, `last_miss_cause.tools_removed` |
| System prompt length change | Undetermined | Undetermined | Draft | Native | `last_miss_cause.system_char_delta` |
| Miss cause totals | Undetermined | Undetermined | Draft | Native | `miss_causes`; map keyed by cause |
| Estimated recache tokens if cold | Undetermined | Undetermined | Draft | Native | `recache_tokens_if_cold` |
| Estimated cache savings | Undetermined | Undetermined | Draft | Calculated / OTel | Requires applicable model/provider price schedules and token counts; label estimates |
| Subagent cache performance | Undetermined | Undetermined | Draft | OTel / Integration | Collect per-agent request usage only if attribution is available |

## 6. Agent state and live execution

References: [Hook lifecycle and payloads][hooks], [Subagents][subagents], [Monitoring][otel].

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Agent state | Undetermined | Undetermined | Draft | Hooks / Calculated | State machine driven by lifecycle events |
| Current workflow phase | Undetermined | Undetermined | Draft | Custom / Integration | Luma workflow state (e.g., implementing, verifying, reviewing) |
| Active subagents | Undetermined | Undetermined | Draft | Hooks | `SubagentStart`, `SubagentStop`; active count and names/types |
| Subagent progress, duration, result | Undetermined | Undetermined | Draft | Hooks / Integration | Track IDs, timestamps, completion and outcome evidence |
| Background jobs / active tool calls | Undetermined | Undetermined | Draft | Hooks / Integration | Outstanding calls from start/result events; correlate IDs |
| Current tool / last tool | Undetermined | Undetermined | Draft | Hooks | `PreToolUse`, `PostToolUse`, `PostToolUseFailure` |
| Tool execution time | Undetermined | Undetermined | Draft | Hooks / OTel | Duration from event pairs or telemetry |
| Total tool calls | Undetermined | Undetermined | Draft | Hooks / OTel | Count starts separately from resolved successes/failures |
| Tool failures / failure rate | Undetermined | Undetermined | Draft | Hooks / OTel | Failure events and tool results; deduplicate |
| Tool type breakdown | Undetermined | Undetermined | Draft | Hooks / OTel | Aggregate by tool name |
| Last error / blocked reason | Undetermined | Undetermined | Draft | Hooks / Integration | Sanitized summary; avoid raw secrets or prompt content |
| Waiting for permission | Undetermined | Undetermined | Draft | Hooks | `PermissionRequest`, resolution via subsequent events; may require timeout/reconciliation |
| Waiting for MCP user input | Undetermined | Undetermined | Draft | Hooks | `Elicitation`, `ElicitationResult` |
| Permission denials | Undetermined | Undetermined | Draft | Hooks / OTel | `PermissionDenied`, tool-decision events |
| Notification / attention required | Undetermined | Undetermined | Draft | Hooks | `Notification` and acknowledgement/expiry policy |
| Last response completed | Undetermined | Undetermined | Draft | Hooks | `Stop`; distinguish from session termination |
| Interrupted/aborted turn | Undetermined | Undetermined | Draft | Hooks | `Interrupt`, `StopFailure` |
| Parallel agent/team activity | Undetermined | Undetermined | Draft | Hooks / Integration | Teammate idle, active tasks, agent registry, coordinator tracking |
| Concurrent local sessions | Undetermined | Undetermined | Draft | Integration / OS | Host process/session registry |
| Active agents across machines | Undetermined | Undetermined | Draft | Integration / OTel | Central Luma registry with heartbeats |
| Last heartbeat / telemetry freshness | Undetermined | Undetermined | Draft | Integration / Calculated | Observation time and age |
| Session health | Undetermined | Undetermined | Draft | Calculated / Integration | Explicit status + liveness; unknown when evidence is stale |
| Instruction files loaded | Undetermined | Undetermined | Draft | Hooks | `InstructionsLoaded` |
| Configuration changes | Undetermined | Undetermined | Draft | Hooks | `ConfigChange` |
| Directory/file changes | Undetermined | Undetermined | Draft | Hooks | `CwdChanged`, `DirectoryAdded`, configured `FileChanged` |

Suggested execution states: starting, idle, processing, executing tools, waiting for user, waiting for permission, waiting for subagent, compacting, interrupted, failed, ended, unknown. These are Luma-derived states, not an authoritative native Claude Code enum. When events cannot distinguish model thinking from other processing, use a broader state rather than claiming precision.

## 7. Work management and workflow

References: [Hooks][hooks] (native task lifecycle events), plus the documentation of whichever work tracker Luma integrates. External work-item fields are not part of Claude Code's status-line input.

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Current work item | Undetermined | Undetermined | Draft | Task tracker | ID, title, optionally a clickable link |
| Task completion | Undetermined | Undetermined | Draft | Task tracker | Completed/total and progress calculation |
| Current task / subtask | Undetermined | Undetermined | Draft | Task tracker / Hooks | Active task identity and parent |
| Work item status | Undetermined | Undetermined | Draft | Task tracker | Authoritative workflow state |
| Work item priority | Undetermined | Undetermined | Draft | Task tracker | Tracker-defined priority |
| Epic / parent work item | Undetermined | Undetermined | Draft | Task tracker | Parent identity and link |
| Blocked/dependency state | Undetermined | Undetermined | Draft | Task tracker | Blocker count and reason |
| Work item assignee / owner | Undetermined | Undetermined | Draft | Task tracker | Agent or person assignment |
| Work item elapsed time | Undetermined | Undetermined | Draft | Task tracker / Calculated | Time since work start |
| Work queue / next item | Undetermined | Undetermined | Draft | Task tracker / Integration | Assigned or queued work |
| Checklist/acceptance criteria progress | Undetermined | Undetermined | Draft | Task tracker / Integration | Verified criterion counts; not inferred from text alone |
| Retry / attempt count | Undetermined | Undetermined | Draft | Integration | Workflow execution attempt ID and counter |
| Workflow steps completed | Undetermined | Undetermined | Draft | Integration | Completed steps / total |
| Verification / reviewer state | Undetermined | Undetermined | Draft | Integration | Independent checks and reviewer verdict |
| Pending human approval | Undetermined | Undetermined | Draft | Integration | Workflow approval gate |
| Deliverable/artifact availability | Undetermined | Undetermined | Draft | Integration | Artifact ID, link and delivery state |

## 8. Testing, quality, PRs and delivery

References: [Native PR fields][native], [GitHub CLI PR view][gh], [Git status][git-status]. Test/CI results require an integration appropriate to the repository.

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Last test result | Undetermined | Undetermined | Draft | Test integration | Pass/fail/error plus timestamp |
| Test suite progress | Undetermined | Undetermined | Draft | Test integration | Running/completed test counts |
| Tests passed/failed/skipped | Undetermined | Undetermined | Draft | Test integration | Structured test reports |
| Last test duration | Undetermined | Undetermined | Draft | Test integration | Runner result |
| Coverage | Undetermined | Undetermined | Draft | Test integration | Coverage report; distinguish line/branch coverage |
| Build status | Undetermined | Undetermined | Draft | Integration | Build runner or CI |
| Lint/format/typecheck status | Undetermined | Undetermined | Draft | Integration | Validator results |
| Security/dependency scan status | Undetermined | Undetermined | Draft | Integration | Scanner summary |
| PR/review status | Excluded | Undetermined | Draft | Native / Integration | `pr.review_state` |
| PR/MR number | Excluded | Undetermined | Draft | Native | `pr.number` |
| PR/MR URL | Undetermined | Undetermined | Draft | Native | `pr.url` |
| PR vs merge request | Undetermined | Undetermined | Draft | Native | `pr.kind` (GitLab MR marker when present) |
| CI checks / pipeline state | Undetermined | Undetermined | Draft | Integration | GitHub/GitLab/CI provider |
| Mergeability / required checks | Undetermined | Undetermined | Draft | Integration | Source-host API or CLI |
| Unresolved review comments | Undetermined | Undetermined | Draft | Integration | Source-host data |
| Release/deployment state | Undetermined | Undetermined | Draft | Integration | Release or deployment system |
| Target environment | Undetermined | Undetermined | Draft | Integration | Development/staging/production etc. |

**Why these ratings.** Draft, set 2026-12-17; only rated rows are listed.

- **PR/review status** (slim Excluded, full Undetermined): Nothing is missed: the harness already shows the pull request. Source: [research-hud.md](research-hud.md).
- **PR/MR number** (slim Excluded, full Undetermined): Nothing is missed: the harness already shows the pull request. Source: [research-hud.md](research-hud.md).

## 9. Skills, tools, configuration and extensions

References: [Skills][skills], [MCP][mcp], [Settings][settings], [Hooks][hooks], [Monitoring][otel].

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Loaded skills | Undetermined | High | Draft | OTel / Hooks / Integration | Skill activation events and supported tool observations; not every discoverable skill is loaded |
| Available skills | Undetermined | Undetermined | Draft | Configuration | Discoverable skills, distinct from activated skills |
| Active skill / command | Undetermined | Undetermined | Draft | OTel / Hooks | Skill activation/prompt-expansion observations |
| MCP servers | Undetermined | High | Draft | Configuration / OTel | Configured server names plus observed connection states |
| MCP connected/disconnected/error count | Undetermined | Undetermined | Draft | OTel / Integration | Server connection telemetry or supported status integration |
| MCP tool activity | Undetermined | Undetermined | Draft | Hooks / OTel | Tool names and completion status |
| Installed / loaded plugins | Undetermined | Undetermined | Draft | Configuration / OTel | Plugin inventory and load events |
| Available agent types | Undetermined | Undetermined | Draft | Configuration | Agent definitions |
| Hook execution health | Undetermined | Undetermined | Draft | OTel / Integration | Hook start/complete, failures and duration |
| Effective settings sources | Undetermined | Undetermined | Draft | Configuration | Supported settings resolution and precedence; do not show raw secrets |
| Policy / access restrictions | Undetermined | Undetermined | Draft | Configuration / OTel | Relevant enforced policy observations where available |
| Telemetry export health | Undetermined | Undetermined | Draft | Integration / OTel | Collector health and last successful observation |

**Why these ratings.** Draft, set 2026-12-17; only rated rows are listed.

- **Loaded skills** (slim Undetermined, full High): Without it, you do not notice skills crowding context, or that the skill you expected is not loaded and the agent is working without it. Source: [research-lines.md](research-lines.md), the `full.context` view.
- **MCP servers** (slim Undetermined, full High): Without it, you learn a server has disconnected only when a tool call fails, and you do not see idle servers taking context. Source: the `full.context` sketch in research-segment.md.

## 10. Host, environment and resources

| Information | Slim | Full | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- | --- |
| Hostname | Undetermined | Undetermined | Draft | OS | Machine name or Luma host label |
| CPU and memory | Undetermined | Undetermined | Draft | OS | Host utilization and Claude process/tree CPU and resident memory |
| OS / architecture | Undetermined | Undetermined | Draft | OS | Platform and machine architecture |
| Local user | Undetermined | Undetermined | Draft | OS | Non-sensitive display label |
| Local vs SSH / container / VM | Undetermined | Undetermined | Draft | OS / Integration | Known execution environment metadata |
| Process ID | Undetermined | Undetermined | Draft | OS | Actual Claude Code process identity, not status-line subprocess PID |
| Disk free / workspace size | Undetermined | Undetermined | Draft | OS | Filesystem capacity; cache expensive directory walks |
| GPU utilization | Undetermined | Undetermined | Draft | OS / Integration | Only if local work actually uses a GPU |
| Network / API connectivity | Undetermined | Undetermined | Draft | Integration / OS | Observed reachability, not inferred from one tool timeout |
| System clock / timezone | Undetermined | Undetermined | Draft | OS | Local clock |
| Terminal size | Undetermined | Undetermined | Draft | Native environment | `COLUMNS`, `LINES` passed to status-line command; not JSON |
| Terminal multiplexer pane/session | Undetermined | Undetermined | Draft | OS / Configuration | tmux, screen or supported terminal metadata |
| Collector / agent heartbeat | Undetermined | Undetermined | Draft | Integration | Freshness of the Luma collector |

## 11. Implementation considerations

- Make each display segment independently configurable; support compact, detailed and diagnostic layouts.
- Keep rendering cheap: read native JSON and cached observations locally. Collect network, CI and work-tracker data out of band with bounded timeouts.
- Use a session ID plus host/collector identity for state correlation. Persist hook observations atomically and reconcile missing terminal events, resumed sessions and concurrent calls. Do not silently combine separate sessions.
- Use event-driven status refreshes plus an optional `statusLine.refreshInterval` for countdowns and background activity. See [refresh behavior][refresh].
- Preserve the distinction between missing, unavailable, zero and stale data. Render unavailable fields as hidden or unknown—not a fabricated value. Do not double-count account-wide usage across multiple sessions.
- Distinguish authoritative source fields from Luma estimates. Store sample timestamps, scope and source with each metric.
- Support clickable task, PR and documentation links using terminal OSC 8 where supported. See [clickable links][links].
- Never display or persist raw OAuth tokens, API keys, authorization headers, sensitive prompt contents or full tool arguments/results by default. Redact remote URLs and sensitive local path components where appropriate.
- Transcripts are a fallback, not a stable status-line API. Prefer native inputs, documented hooks, supported telemetry, and direct integration APIs.
- Verify field availability against installed Claude Code versions. In particular, newer prompt-cache and gateway spend fields, GitLab MR support, and lifecycle hooks may not exist in older releases.
- This catalog covers every field documented in the status-line JSON schema reviewed on the date above, including the nested context, cache, worktree, PR and spend-limit fields. It also catalogs practical additional information obtainable through integrations; arbitrary custom sources make a literally exhaustive list of all possible display data impossible.

## More detailed documentation

- [Claude Code status line — available data and complete JSON schema][native]
- [Context window fields][context]
- [Gateway spend limits][spend]
- [Prompt-cache fields][cache] and [cache miss causes][miss]
- [Status-line rate limit example][rate]
- [Status-line update triggers][refresh] and [clickable hyperlinks][links]
- [Claude Code hooks — lifecycle and event payloads][hooks]
- [Claude Code OpenTelemetry — metrics, events and traces][otel]
- [Claude Code settings and precedence][settings]
- [Claude Code session mechanics and context][how]
- [Claude Code subagents][subagents]
- [Claude Code skills][skills]
- [Claude Code MCP][mcp]
- [Git status][git-status], [Git worktrees][git-worktree], [Git diff][git-diff]
- [GitHub CLI pull request details][gh]

[native]: https://code.claude.com/docs/en/statusline#available-data
[context]: https://code.claude.com/docs/en/statusline#context-window-fields
[spend]: https://code.claude.com/docs/en/statusline#spend-limit-fields
[cache]: https://code.claude.com/docs/en/statusline#prompt-cache-fields
[miss]: https://code.claude.com/docs/en/statusline#last-miss-cause
[rate]: https://code.claude.com/docs/en/statusline#rate-limit-usage
[refresh]: https://code.claude.com/docs/en/statusline#when-the-status-line-updates
[links]: https://code.claude.com/docs/en/statusline#clickable-links
[hooks]: https://code.claude.com/docs/en/hooks
[otel]: https://code.claude.com/docs/en/monitoring-usage
[settings]: https://code.claude.com/docs/en/settings
[how]: https://code.claude.com/docs/en/how-claude-code-works
[subagents]: https://code.claude.com/docs/en/sub-agents
[skills]: https://code.claude.com/docs/en/skills
[mcp]: https://code.claude.com/docs/en/mcp
[git-status]: https://git-scm.com/docs/git-status
[git-worktree]: https://git-scm.com/docs/git-worktree
[git-diff]: https://git-scm.com/docs/git-diff
[gh]: https://cli.github.com/manual/gh_pr_view
