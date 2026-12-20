# Agent Session Data Catalog

Everything we could display.

## Claude Code status line and session observability

Reference inventory, reviewed December 16, 2026.

Claude Code's custom status line can display session data supplied to a local command as JSON, as well as data collected independently from Git, hooks, telemetry, task trackers, operating-system utilities and Luma integrations. This document is a catalog of possible information, not a recommendation to show it all at once.

Every row has a **Value**: how much showing it is worth to a person, by the *Information Value Test* in the [design principles](design-principles.md). It replaced a slim and a full priority on December 18, 2026, when slim and full views were replaced ([mvp-pivot-proposal.md](mvp-pivot-proposal.md)); each row's value was set from the higher of the two, then reviewed with the maintainer where they differed. Rows not yet researched are **Undetermined**. Each table is followed by **Why these ratings**: for every rated row, what you would miss without it: the decision it helps with, the mistake it prevents, or the place it helps you find when switching tasks; or, for a low rating, why nothing is missed. Then the research it came from. A description of what the row is does not count as a reason. A rating without a reason is not set.

**What counts as a reason.** Overlap counts: "the colors already say when to reset, so this adds less" is about information, one segment making another less informative. Presentation does not: "this beside that is confusing" is about display, which belongs to segment groups and their mockups (ADR-0020). A cost such as "it takes a lot of room" is noted beside the reason, not folded into the value.

Research flows both ways between this catalog and each segment group's
`research.md` in [segment-groups/](segment-groups/). Whichever is newer and
better founded updates the other: when a segment group's research sets or
corrects a value, the row here is updated and cites that research; when a
value here is set first, the segment groups that consider the row are
updated. Each change cites its source and date. A row's value guides its
segment's default, always, auto or never, which its segment group's
mockup decides.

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

**Value** levels. **Core** = nearly everyone needs it, nearly always. **High** = clearly changes what people do, or helps them find their place. **Medium** = helps some people, some of the time. **Low** = may have some value, perhaps interesting, but rarely changes anything. **Excluded** = deliberately never shown: worthless here, already shown by the harness, or against a rule such as "used, never remaining". **Undetermined** = not yet researched; the default for every row. These are values, not build priorities.

**A value can depend on the situation,** written as a value at rest and a value when it matters: "Low; High when off pace". The *when* is of three kinds: a **condition** Luma HUD can detect from data, such as off pace; an **account**, such as API-key or subscription; or a **goal** the agent can recognize in the conversation, such as auditing tokens, for which it suggests showing the segment, never turning it on unasked. A condition becomes a first draft of the segment's *auto* condition.

**Status** says how settled a row's priority is, with the glossary's vocabulary. **Draft** = a guess from reading the documentation, awaiting the maintainer's review; not yet researched, measured or tried in a HUD. **Provisional** = in use, on trial, cheap to change. **Stable** = settled; other things depend on it. Only the maintainer moves a row to Provisional or Stable. Every row is Draft today, and every priority Undetermined.

## 1. Project, workspace and Git

References: [Status-line fields][native], [Git status][git-status], [Git worktrees][git-worktree], [Git diff][git-diff].

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Project/repository | Undetermined | Draft | Native / Git | `workspace.project_dir`; `workspace.repo.name` |
| Repository host | Undetermined | Draft | Native | `workspace.repo.host` |
| Repository owner/namespace | Undetermined | Draft | Native | `workspace.repo.owner` |
| Current working directory | Undetermined | Draft | Native | `workspace.current_dir` (preferred); `cwd` |
| Launch/project directory | Undetermined | Draft | Native | `workspace.project_dir` |
| Additional accessible directories | Undetermined | Draft | Native | `workspace.added_dirs`; count or names |
| Git branch | High | Draft | Git / Native | `git branch --show-current`; native `worktree.branch` only in applicable worktree sessions |
| Worktree | Undetermined | Draft | Native / Git | `workspace.git_worktree`; `worktree.name` |
| Worktree path | Undetermined | Draft | Native / Git | `worktree.path`; Git worktree list |
| Worktree branch | Undetermined | Draft | Native / Git | `worktree.branch` |
| Original directory before worktree | Undetermined | Draft | Native | `worktree.original_cwd` |
| Original branch before worktree | Undetermined | Draft | Native | `worktree.original_branch` |
| Clean/dirty repository | High | Draft | Git | Porcelain status |
| Uncommitted files | Medium | Draft | Git | Count distinct changed paths |
| Staged changes | Undetermined | Draft | Git | Staged file count |
| Unstaged changes | Undetermined | Draft | Git | Modified file count |
| Untracked files | Undetermined | Draft | Git | Untracked file count |
| Merge conflicts | Undetermined | Draft | Git | Unmerged paths |
| Ahead/behind upstream | Medium | Draft | Git | Upstream divergence; last fetched state |
| Upstream branch | Undetermined | Draft | Git | Tracking branch |
| Commit SHA | Undetermined | Draft | Git | Short HEAD hash |
| Detached HEAD | Low; High when HEAD is detached | Draft | Git | Detect branch absence and valid HEAD |
| Last commit | Undetermined | Draft | Git | Subject, age, author |
| Stashes | Low | Draft | Git | Stash count |
| Remote synchronization | Undetermined | Draft | Git / Calculated | Last fetch or push observation; do not imply live remote status |
| Merge/rebase/cherry-pick in progress | Undetermined | Draft | Git | Repository operation state |
| Lines added/removed | Undetermined | Draft | Native / Git | `cost.total_lines_added`, `cost.total_lines_removed`; separately label Git diff counts |
| Files changed in session | Undetermined | Draft | Hooks / OTel | Track unique edit paths; not equivalent to dirty file count |
| Current diff size | Undetermined | Draft | Git | Staged/unstaged additions and deletions |
| Commits and PRs created | Undetermined | Draft | OTel / Git / Integration | Session counters or explicit tool results |

**Why these ratings.** Draft, set 2026-12-17, revised 2026-12-18; only rated rows are listed.

- **Git branch** (High): Without it, you or an agent can work and commit on the wrong branch, and with several agents in parallel you lose track of which is where; you find out when the pull request is wrong. Sources: [views/slim.core](views/archived/slim.core/README.md) research, *The branch segment*; [research-lines.md](research-lines.md).
- **Clean/dirty repository** (High): Without it, you switch branches, start a new task or hand work to an agent with uncommitted changes lying around, and they get tangled with the next change or lost. Source: [views/slim.core](views/archived/slim.core/README.md) research, *What it shows*.
- **Uncommitted files** (Medium): It tells you how big the pending change is, when that matters: before a commit, a new task or a handover. The `*` already prompts the decision; the size helps some people, some of the time. Source: [research-lines.md](research-lines.md), the `full.git` view.
- **Ahead/behind upstream** (Medium): Without it, you work on a stale base and meet conflicts late, or forget to push. Only as fresh as the last fetch, which Luma HUD never does (R10): ahead is always accurate, behind may be stale. Sources: [views/slim.core](views/archived/slim.core/README.md) research; [research-lines.md](research-lines.md).
- **Detached HEAD** (Low; High when HEAD is detached): Without it, you or an agent commit on a detached HEAD and the work is orphaned when you switch away. It matters only when it happens. Source: [views/slim.core](views/archived/slim.core/README.md) research, *Detached HEAD*.
- **Stashes** (Low): Without it, stashed work is forgotten and eventually lost. It rarely changes a decision mid-session, so it matters to some people, now and then. Source: the `full.git` sketch in research-segment.md.

## 2. Model, runtime and session identity

References: [Status-line fields][native], [Claude Code settings][settings], [Hooks][hooks], [Monitoring][otel].

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Model and version | Core | Draft | Native | `model.display_name`, `model.id` |
| Reasoning effort | Core | Draft | Native | `effort.level`; session setting, not necessarily a subagent's effort |
| Extended thinking enabled | Undetermined | Draft | Native | `thinking.enabled` |
| Fast mode enabled | Undetermined | Draft | Native | `fast_mode` |
| Session name/ID | Undetermined | Draft | Native | `session_name`, `session_id`; display short ID if name absent |
| Prompt/turn identifier | Undetermined | Draft | Native | `prompt_id` |
| Claude Code version | Undetermined | Draft | Native | `version`; distinct from model version |
| Output style | Undetermined | Draft | Native | `output_style.name` |
| Vim mode | Excluded | Draft | Native | `vim.mode` |
| Main configured agent/persona | Undetermined | Draft | Native | `agent.name`; not the list of active subagents |
| Transcript location | Undetermined | Draft | Native | `transcript_path`; optionally a local link |
| Session duration | Undetermined | Draft | Native | `cost.total_duration_ms`; runtime accumulated across resumes |
| API duration | Undetermined | Draft | Native | `cost.total_api_duration_ms` |
| Session start/resume time | Undetermined | Draft | Hooks | `SessionStart` timestamp; track current run separately |
| Time since last user input | Undetermined | Draft | Hooks / Calculated | Last `UserPromptSubmit` |
| Current turn elapsed time | Undetermined | Draft | Hooks / Calculated | Turn start to current time or terminal event |
| Active vs idle time | Undetermined | Draft | OTel / Calculated | Active-time telemetry or observed lifecycle intervals |
| Last activity time | Undetermined | Draft | Hooks / Calculated | Latest relevant event; useful for stalled sessions |
| Session origin / start reason | Undetermined | Draft | Hooks | `SessionStart` source |
| Model switches | Undetermined | Draft | Hooks | `PostModelSwitch` count and latest transition |
| Account/profile | Undetermined | Draft | Configuration / Integration | Configured identity label; not a native status-line field |
| Authentication/provider | Undetermined | Draft | Configuration / OTel | Subscription vs API/cloud provider; never expose credentials |
| Organization/team | Undetermined | Draft | Configuration / OTel | Approved non-secret metadata |
| Permission mode | Excluded | Draft | Hooks / OTel | Hook input where supplied; permission-mode change telemetry |
| Sandbox or isolation policy | Undetermined | Draft | Configuration / Integration | Configured sandbox, remote or container mode; distinguish configured from enforced |

**Why these ratings.** Draft, set 2026-12-17, revised 2026-12-18; only rated rows are listed.

- **Model and version** (Core): Without it, you use the wrong model for the job: a large model on a trivial task wastes tokens and money, and a small one on a hard task produces work you redo. Sources: [views/slim.core](views/archived/slim.core/README.md) mockup; [research-hud.md](research-hud.md).
- **Reasoning effort** (Core): Without it, effort left at max for a simple edit burns tokens and time, and effort left low for hard reasoning gives shallow work. Hidden when unknown. Source: [views/slim.core](views/archived/slim.core/README.md) mockup.
- **Vim mode** (Excluded): Nothing is missed: the harness already shows it. Source: [research-hud.md](research-hud.md).
- **Permission mode** (Excluded): Nothing is missed: the harness already shows it. Source: [research-hud.md](research-hud.md).

## 3. Context, tokens and compaction

References: [Context window fields][context], [Hooks][hooks], [Monitoring][otel], [How Claude Code works][how].

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Context percentage | Core | Draft | Native | `context_window.used_percentage` |
| Context remaining percentage | Excluded | Draft | Native | `context_window.remaining_percentage` |
| Context capacity | Medium | Draft | Native | `context_window.context_window_size` |
| Context input tokens | Undetermined | Draft | Native | `context_window.total_input_tokens` |
| Context output tokens | Undetermined | Draft | Native | `context_window.total_output_tokens` |
| Latest uncached input tokens | Undetermined | Draft | Native | `context_window.current_usage.input_tokens` |
| Latest output tokens | Undetermined | Draft | Native | `context_window.current_usage.output_tokens` |
| Latest cache-write tokens | Undetermined | Draft | Native | `context_window.current_usage.cache_creation_input_tokens` |
| Latest cache-read tokens | Undetermined | Draft | Native | `context_window.current_usage.cache_read_input_tokens` |
| Above 200k-token threshold | Undetermined | Draft | Native | `exceeds_200k_tokens`; fixed threshold, not proof of fullness |
| Full-window utilization | Undetermined | Draft | Calculated | Input tokens divided by model context capacity; distinguish from native percentage |
| Context growth per turn | Undetermined | Draft | Calculated | Compare consecutive harness snapshots, accounting for compaction |
| Estimated turns to compaction | Undetermined | Draft | Calculated | Extrapolation only; highly workload dependent |
| Compaction count | Undetermined | Draft | Hooks / OTel | Count completed `PostCompact` events |
| Compaction in progress | Undetermined | Draft | Hooks | `PreCompact` to `PostCompact`; handle interruptions |
| Last compaction time and trigger | Undetermined | Draft | Hooks / OTel | Compact event timestamps and trigger metadata |
| Context reclaimed | Undetermined | Draft | Calculated | Compare comparable pre/post-compaction observations |
| Total session input/output tokens | Undetermined | Draft | OTel / Transcript | Aggregate usage across requests; not native context totals |
| Per-model token consumption | Undetermined | Draft | OTel | Token metrics grouped by model |
| Token generation speed | Undetermined | Draft | Calculated / OTel | Output token delta / measured generation interval; request-average proxy otherwise |
| Context composition | High | Draft | Integration | Optional explicit context inspection; not a native status-line breakdown |

**Why these ratings.** Draft, set 2026-12-17, revised 2026-12-18; only rated rows are listed.

- **Context percentage** (Core): Without it, you do not see when a session has grown past the point where the model works well, which comes well before compaction, so you keep going when you should reset and start fresh. Nor do you see how much context is gone before the first task, which tells you the setup is bloated. Compaction is the late, costly fallback, not what this is for. Sources: [views/slim.core](views/archived/slim.core/README.md) research, *What context used is for*.
- **Context remaining percentage** (Excluded): Nothing is missed: it is context used, inverted, and showing both invites misreading. Luma HUD says used, never remaining; the [glossary](../glossary.md).
- **Context capacity** (Medium): Without it, a percentage means different things in different windows. The colors, set in tokens by model, already cover the decision to reset; what is left is planning large work, which some people do some of the time. Source: the `full.overview` sketch in research-segment.md.
- **Context composition** (High): Without it, you see context is full but not why, and cannot fix what you cannot see. Nothing else says what is using context. Note: it takes a lot of room. Source: [research-lines.md](research-lines.md), the `full.context` view.

Native context percentages can be relative to the auto-compaction boundary rather than the entire model window in newer versions. Preserve that semantic distinction. The latest request's token counts are not cumulative session consumption.

## 4. Subscription usage, budgets, cost and performance

References: [Status-line fields][native], [Rate limit example][rate], [Spend limits][spend], [Monitoring][otel].

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| 5-hour usage | Core | Draft | Native | `rate_limits.five_hour.used_percentage` |
| 7-day usage | Low; High when off pace | Draft | Native | `rate_limits.seven_day.used_percentage` |
| Usage reset countdowns | Undetermined | Draft | Native / Calculated | `rate_limits.five_hour.resets_at`, `rate_limits.seven_day.resets_at` minus current time |
| Absolute reset times | Low; High when the window is critical | Draft | Native | Same reset timestamps, formatted in local time |
| Remaining subscription allowance | Excluded | Draft | Calculated | 100 minus each available used percentage |
| Usage burn rate | Undetermined | Draft | Calculated | Percentage-point change per hour, sampled within same window |
| Projected limit exhaustion | Undetermined | Draft | Calculated | Estimate from recent positive burn rate; not an entitlement forecast |
| Usage pace vs reset | Undetermined | Draft | Calculated | Compare remaining allowance and time; avoid assuming uniform quota consumption |
| Rate-limit warning/error | Undetermined | Draft | Hooks / OTel | `StopFailure` or API error telemetry; distinguish rate limits from other errors |
| Gateway spend usage | Undetermined | Draft | Native | `rate_limits.spend_limit.used_percentage` |
| Gateway spend reset | Undetermined | Draft | Native | `rate_limits.spend_limit.resets_at` |
| Gateway estimated USD spend | Undetermined | Draft | Native | `rate_limits.spend_limit.used_usd` |
| Gateway USD limit | Undetermined | Draft | Native | `rate_limits.spend_limit.limit_usd` |
| Gateway budget period | Undetermined | Draft | Native | `rate_limits.spend_limit.period` |
| Estimated API cost | High on API-key accounts; Excluded for subscribers | Draft | Native | `cost.total_cost_usd`; list-price-style estimate unless pricing overridden; not subscription billing |
| Estimated remaining gateway budget | Undetermined | Draft | Calculated | Limit minus spend when both exist |
| Cost by model | Undetermined | Draft | OTel | Model-attributed cost counters |
| Cost per task / turn | Undetermined | Draft | Calculated / Integration | Attribute measured usage to a work item or turn |
| Average request latency | Undetermined | Draft | OTel / Calculated | API request durations; report sampling window |
| Time to first token | Undetermined | Draft | OTel / Integration | Only where measured by tracing/provider instrumentation |
| API retries / failed requests | Undetermined | Draft | OTel / Hooks | API error and retry-exhaustion events |
| Multi-session account usage | Undetermined | Draft | Calculated / Integration | Shared quota observations; do not sum identical percentages |

**Why these ratings.** Draft, set 2026-12-17, revised 2026-12-18; only rated rows are listed.

- **5-hour usage** (Core): Without it, you hit the limit mid-task and are locked out until the window resets. Seen in time, you slow down, switch to a cheaper model, or hand work off first. Source: [views/slim.core](views/archived/slim.core/README.md) mockup and research.
- **7-day usage** (Low; High when off pace): Without it, a heavy week reaches the weekly limit unseen, and a lockout lasts days. It says something only when off pace, which the five-hour window does not show. Sources: [research-hud.md](research-hud.md); [views/slim.core](views/archived/slim.core/README.md) mockup, candidates.
- **Absolute reset times** (Low; High when the window is critical): Without it, you cannot plan around a limit: whether to wait for the reset or switch to other work. Matters once the window is close to running out; the pace colors already say whether you will make it. Source: the `full.overview` sketch in research-segment.md.
- **Remaining subscription allowance** (Excluded): Nothing is missed: it is the usage windows, inverted. Luma HUD says used, never remaining; the [glossary](../glossary.md).
- **Estimated API cost** (High on API-key accounts; Excluded for subscribers): On an API-key account, without it spend accumulates unnoticed, and a runaway session costs real money before you look. Never shown to subscribers: their figure is not their bill, and would mislead. Sources: [views/slim.core](views/archived/slim.core/README.md) mockup; [research-hud.md](research-hud.md).

Usage windows may not be supplied for every account/provider; an expired window can disappear until new data arrives. The spend-limit fields are gateway-specific, with some dollar amounts arriving less frequently.

## 5. Prompt cache

References: [Prompt-cache fields][cache], [Miss causes][miss], [Monitoring][otel].

All paths below have prefix `prompt_cache.`. This native object covers the main conversation, not every subagent. It becomes available after an API response on supported Claude Code versions.

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Prompt-cache hit rate | Undetermined | Draft | Native | `hit_ratio`; ratio of cached input tokens, not percentage of requests |
| Cache warmth | Undetermined | Draft | Native | `warm` |
| Caching observed | Undetermined | Draft | Native | `caching_observed` |
| Cache lifetime/TTL | Undetermined | Draft | Native | `ttl` |
| Cache expiration | Undetermined | Draft | Native | `expires_at` |
| Cache expiration countdown | Undetermined | Draft | Native / Calculated | Expiration timestamp minus now |
| Main conversation request count | Undetermined | Draft | Native | `requests` |
| Cache misses | Undetermined | Draft | Native | `misses` |
| Expected cache rebuilds | Undetermined | Draft | Native | `expected_rebuilds` |
| Total cache-write tokens | Undetermined | Draft | Native | `cache_write_tokens` |
| Tokens recached after misses | Undetermined | Draft | Native | `miss_recache_tokens` |
| Last cache miss time | Undetermined | Draft | Native | `last_miss_at` |
| Last likely miss cause | Undetermined | Draft | Native | `last_miss_cause.causes` |
| Tools added/removed at last miss | Undetermined | Draft | Native | `last_miss_cause.tools_added`, `last_miss_cause.tools_removed` |
| System prompt length change | Undetermined | Draft | Native | `last_miss_cause.system_char_delta` |
| Miss cause totals | Undetermined | Draft | Native | `miss_causes`; map keyed by cause |
| Estimated recache tokens if cold | Undetermined | Draft | Native | `recache_tokens_if_cold` |
| Estimated cache savings | Undetermined | Draft | Calculated / OTel | Requires applicable model/provider price schedules and token counts; label estimates |
| Subagent cache performance | Undetermined | Draft | OTel / Integration | Collect per-agent request usage only if attribution is available |

## 6. Agent state and live execution

References: [Hook lifecycle and payloads][hooks], [Subagents][subagents], [Monitoring][otel].

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Agent state | Undetermined | Draft | Hooks / Calculated | State machine driven by lifecycle events |
| Agents waiting for you | Low; High when any agent is waiting | Draft | Hooks / Calculated | Count of sessions waiting on the person for approval, an answer or a review, across sessions. Availability unknown; lead: Claude Code's Notification hook, recorded per session in Luma HUD's state |
| Agents waiting on other agents | Undetermined | Draft | Hooks / Integration | Agents blocked on another agent's result. Availability unknown |
| Agent wait time, and stalled agents | Undetermined | Draft | Hooks / Calculated | How long an agent has been waiting on another, so one that has stalled stands out. Availability unknown |
| Current workflow phase | Undetermined | Draft | Custom / Integration | Luma workflow state (e.g., implementing, verifying, reviewing) |
| Active subagents | Undetermined | Draft | Hooks | `SubagentStart`, `SubagentStop`; active count and names/types |
| Subagent progress, duration, result | Undetermined | Draft | Hooks / Integration | Track IDs, timestamps, completion and outcome evidence |
| Background jobs / active tool calls | Undetermined | Draft | Hooks / Integration | Outstanding calls from start/result events; correlate IDs |
| Current tool / last tool | Undetermined | Draft | Hooks | `PreToolUse`, `PostToolUse`, `PostToolUseFailure` |
| Tool execution time | Undetermined | Draft | Hooks / OTel | Duration from event pairs or telemetry |
| Total tool calls | Undetermined | Draft | Hooks / OTel | Count starts separately from resolved successes/failures |
| Tool failures / failure rate | Undetermined | Draft | Hooks / OTel | Failure events and tool results; deduplicate |
| Tool type breakdown | Undetermined | Draft | Hooks / OTel | Aggregate by tool name |
| Last error / blocked reason | Undetermined | Draft | Hooks / Integration | Sanitized summary; avoid raw secrets or prompt content |
| Waiting for permission | Undetermined | Draft | Hooks | `PermissionRequest`, resolution via subsequent events; may require timeout/reconciliation |
| Waiting for MCP user input | Undetermined | Draft | Hooks | `Elicitation`, `ElicitationResult` |
| Permission denials | Undetermined | Draft | Hooks / OTel | `PermissionDenied`, tool-decision events |
| Notification / attention required | Undetermined | Draft | Hooks | `Notification` and acknowledgement/expiry policy |
| Last response completed | Undetermined | Draft | Hooks | `Stop`; distinguish from session termination |
| Interrupted/aborted turn | Undetermined | Draft | Hooks | `Interrupt`, `StopFailure` |
| Parallel agent/team activity | Undetermined | Draft | Hooks / Integration | Teammate idle, active tasks, agent registry, coordinator tracking |
| Concurrent local sessions | Undetermined | Draft | Integration / OS | Host process/session registry |
| Active agents across machines | Undetermined | Draft | Integration / OTel | Central Luma registry with heartbeats |
| Last heartbeat / telemetry freshness | Undetermined | Draft | Integration / Calculated | Observation time and age |
| Session health | Undetermined | Draft | Calculated / Integration | Explicit status + liveness; unknown when evidence is stale |
| Instruction files loaded | Undetermined | Draft | Hooks | `InstructionsLoaded` |
| Configuration changes | Undetermined | Draft | Hooks | `ConfigChange` |
| Directory/file changes | Undetermined | Draft | Hooks | `CwdChanged`, `DirectoryAdded`, configured `FileChanged` |

**Why these ratings.** Draft, set 2026-12-18; only rated rows are listed.

- **Agents waiting for you** (Low; High when any agent is waiting): Running several agents, the bottleneck is the person: an agent waiting for an approval, an answer or a review is not working, and without this you find out only when you look. With none waiting there is nothing to say. High is to be confirmed with use. Source: the maintainer, 2026-12-18.

Suggested execution states: starting, idle, processing, executing tools, waiting for user, waiting for permission, waiting for subagent, compacting, interrupted, failed, ended, unknown. These are Luma-derived states, not an authoritative native Claude Code enum. When events cannot distinguish model thinking from other processing, use a broader state rather than claiming precision.

## 7. Work management and workflow

References: [Hooks][hooks] (native task lifecycle events), plus the documentation of whichever work tracker Luma integrates. External work-item fields are not part of Claude Code's status-line input.

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Current work item | Undetermined | Draft | Task tracker | ID, title, optionally a clickable link |
| Task completion | Undetermined | Draft | Task tracker | Completed/total and progress calculation |
| Current task / subtask | Undetermined | Draft | Task tracker / Hooks | Active task identity and parent |
| Work item status | Undetermined | Draft | Task tracker | Authoritative workflow state |
| Work item priority | Undetermined | Draft | Task tracker | Tracker-defined priority |
| Epic / parent work item | Undetermined | Draft | Task tracker | Parent identity and link |
| Blocked/dependency state | Undetermined | Draft | Task tracker | Blocker count and reason |
| Work item assignee / owner | Undetermined | Draft | Task tracker | Agent or person assignment |
| Work item elapsed time | Undetermined | Draft | Task tracker / Calculated | Time since work start |
| Work queue / next item | Undetermined | Draft | Task tracker / Integration | Assigned or queued work |
| Issues assigned to you | Undetermined | Draft | Integration | Source-host data, cached outside `render`, since `render` never uses the network (R10) |
| Checklist/acceptance criteria progress | Undetermined | Draft | Task tracker / Integration | Verified criterion counts; not inferred from text alone |
| Retry / attempt count | Undetermined | Draft | Integration | Workflow execution attempt ID and counter |
| Workflow steps completed | Undetermined | Draft | Integration | Completed steps / total |
| Verification / reviewer state | Undetermined | Draft | Integration | Independent checks and reviewer verdict |
| Pending human approval | Undetermined | Draft | Integration | Workflow approval gate |
| Deliverable/artifact availability | Undetermined | Draft | Integration | Artifact ID, link and delivery state |

## 8. Testing, quality, PRs and delivery

References: [Native PR fields][native], [GitHub CLI PR view][gh], [Git status][git-status]. Test/CI results require an integration appropriate to the repository.

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Last test result | Undetermined | Draft | Test integration | Pass/fail/error plus timestamp |
| Test suite progress | Undetermined | Draft | Test integration | Running/completed test counts |
| Tests passed/failed/skipped | Undetermined | Draft | Test integration | Structured test reports |
| Last test duration | Undetermined | Draft | Test integration | Runner result |
| Coverage | Undetermined | Draft | Test integration | Coverage report; distinguish line/branch coverage |
| Build status | Undetermined | Draft | Integration | Build runner or CI |
| Lint/format/typecheck status | Undetermined | Draft | Integration | Validator results |
| Security/dependency scan status | Undetermined | Draft | Integration | Scanner summary |
| PR/review status | Undetermined | Draft | Native / Integration | `pr.review_state` |
| PR/MR number | Undetermined | Draft | Native | `pr.number` |
| PR/MR URL | Undetermined | Draft | Native | `pr.url` |
| PR vs merge request | Undetermined | Draft | Native | `pr.kind` (GitLab MR marker when present) |
| CI checks / pipeline state | Undetermined | Draft | Integration | GitHub/GitLab/CI provider |
| Mergeability / required checks | Undetermined | Draft | Integration | Source-host API or CLI |
| Unresolved review comments | Undetermined | Draft | Integration | Source-host data |
| PRs awaiting your review, this project | Undetermined | Draft | Integration | Source-host data, cached outside `render` (R10) |
| New reviews on your PRs | Undetermined | Draft | Integration | Source-host data, cached outside `render` (R10) |
| Release/deployment state | Undetermined | Draft | Integration | Release or deployment system |
| Target environment | Undetermined | Draft | Integration | Development/staging/production etc. |

**Why these ratings.** Draft, set 2026-12-17, revised 2026-12-18; only rated rows are listed.

- **PR/review status** (Undetermined): Undetermined: it was excluded because the harness was found to show the pull request already. To rate once what Claude Code shows today is checked. Source: [research-hud.md](research-hud.md).
- **PR/MR number** (Undetermined): Undetermined: the same as PR/review status. Source: [research-hud.md](research-hud.md).

## 9. Skills, tools, configuration and extensions

References: [Skills][skills], [MCP][mcp], [Settings][settings], [Hooks][hooks], [Monitoring][otel].

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Loaded skills | Low; High when auditing or budgeting tokens | Draft | OTel / Hooks / Integration | Skill activation events and supported tool observations; not every discoverable skill is loaded |
| Available skills | Undetermined | Draft | Configuration | Discoverable skills, distinct from activated skills |
| Active skill / command | Undetermined | Draft | OTel / Hooks | Skill activation/prompt-expansion observations |
| MCP servers | Low; High when a server in use has disconnected, or when auditing or budgeting tokens | Draft | Configuration / OTel | Configured server names plus observed connection states |
| MCP connected/disconnected/error count | Undetermined | Draft | OTel / Integration | Server connection telemetry or supported status integration |
| MCP tool activity | Undetermined | Draft | Hooks / OTel | Tool names and completion status |
| Installed / loaded plugins | Undetermined | Draft | Configuration / OTel | Plugin inventory and load events |
| Available agent types | Undetermined | Draft | Configuration | Agent definitions |
| Hook execution health | Undetermined | Draft | OTel / Integration | Hook start/complete, failures and duration |
| Effective settings sources | Undetermined | Draft | Configuration | Supported settings resolution and precedence; do not show raw secrets |
| Policy / access restrictions | Undetermined | Draft | Configuration / OTel | Relevant enforced policy observations where available |
| Telemetry export health | Undetermined | Draft | Integration / OTel | Collector health and last successful observation |

**Why these ratings.** Draft, set 2026-12-17, revised 2026-12-18; only rated rows are listed.

- **Loaded skills** (Low; High when auditing or budgeting tokens): Skills are part of what every fresh session starts with, so they show what a reset costs before anything is done: what is looked at when auditing or budgeting tokens, a goal the agent can recognize and suggest for. Otherwise which skills are loaded rarely changes what you do. Source: [research-lines.md](research-lines.md), the `full.context` view.
- **MCP servers** (Low; High when a server in use has disconnected, or when auditing or budgeting tokens): Without it, you learn a server you rely on has disconnected only when a tool call fails; and idle servers take context, which matters when auditing or budgeting tokens. Otherwise it rarely changes what you do. Source: the `full.context` sketch in research-segment.md.

## 10. Host, environment and resources

| Information | Value | Status | Data source | Field or collection method |
| --- | --- | --- | --- | --- |
| Hostname | Undetermined | Draft | OS | Machine name or Luma host label |
| CPU and memory | Undetermined | Draft | OS | Host utilization and Claude process/tree CPU and resident memory |
| OS / architecture | Undetermined | Draft | OS | Platform and machine architecture |
| Local user | Undetermined | Draft | OS | Non-sensitive display label |
| Local vs SSH / container / VM | Undetermined | Draft | OS / Integration | Known execution environment metadata |
| Process ID | Undetermined | Draft | OS | Actual Claude Code process identity, not status-line subprocess PID |
| Disk free / workspace size | Undetermined | Draft | OS | Filesystem capacity; cache expensive directory walks |
| GPU utilization | Undetermined | Draft | OS / Integration | Only if local work actually uses a GPU |
| Network / API connectivity | Undetermined | Draft | Integration / OS | Observed reachability, not inferred from one tool timeout |
| System clock / timezone | Undetermined | Draft | OS | Local clock |
| Terminal size | Undetermined | Draft | Native environment | `COLUMNS`, `LINES` passed to status-line command; not JSON |
| Terminal multiplexer pane/session | Undetermined | Draft | OS / Configuration | tmux, screen or supported terminal metadata |
| Collector / agent heartbeat | Undetermined | Draft | Integration | Freshness of the Luma collector |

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
