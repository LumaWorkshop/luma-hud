# `group.cost_overview` research

What was tried, measured or weighed for this segment group alone: evidence
and options, not the design, which is in its [design](design.md)
(ADR-0020). Research that applies to every segment group belongs in the
`research-*.md` documents in `docs/design/` instead.
**Draft, awaiting the maintainer's review.**

## Catalog rows

The rows of the [catalog](../../agent-session-data-catalog.md) considered
for this segment group. Research flows both ways: when this research sets
or corrects a value, update the catalog row and cite this document; when
the catalog's value is newer, update this table and cite the catalog.

| Catalog row | Value | Segment | Why |
|---|---|---|---|
| Estimated API cost | High on API-key accounts; Excluded for subscribers | `cost.session` | On an API-key account, spend accumulates unnoticed, and a runaway session costs real money before anyone looks. For subscribers it is not their bill, and would mislead |
| Gateway spend usage, limit, reset | Undetermined | None | A gateway's budget, `rate_limits.spend_limit`; usage-like, for accounts behind a gateway |
| Cost by model | Undetermined | None | Needs telemetry |
| Cost per task or turn | Undetermined | None | Needs memory between updates, or an integration |

## What is known

- **The figure is Claude Code's own,** `cost.total_cost_usd`: a list-price
  estimate of the session's API cost, unless pricing is overridden. It is
  not subscription billing. [Docs, from the catalog]
- **Before the first response it is $0.00,** which v0.2 and v0.3 show as
  nothing.
- **A subscriber's five-hour window vanishes for a moment at a reset,** so
  any usage window, seven-day included, marks a subscription; v0.3 reads
  both, so cost never flashes up for a subscriber.

## Default amounts

Checked on 2026-12-18, fresh from the web, at the maintainer's request,
kept short since per session is a stopgap until per day. Claude Code's
cost docs, *Manage costs effectively*, say:

> "Across enterprise deployments, the average cost is around $13 per
> developer per active day and $150-250 per developer per month, with costs
> remaining below $30 per active day for 90% of users."

No model is named; costs "vary widely based on model selection, codebase
size, and usage patterns". The figures remembered before, about $6 a day
and below $12 for 90%, are out of date.

**First used as a rule:** amber at the average day, red at the 90th
percentile, so $13 and $30 a session. Replaced the same day by a guess per
session, in *Sessions and their cost*: a whole day in one session would
almost never show.

Source: [Manage costs effectively](https://code.claude.com/docs/en/costs).

## Sessions and their cost

Researched on 2026-12-18, fresh from the web, at the maintainer's request,
to turn the daily figures into a guess per session, good enough for the
MVP.

- **No published figure for sessions per day,** and no cost per session
  from Anthropic.
- [Docs] Anthropic's study of about 400,000 sessions: a typical session
  has about 4 prompts, each setting off about 10 actions.
- [Measured, small] Heavy users: about 27 to 40 sessions a day, likely
  counting subagents.
- [Measured] OpenRouter, median cost per session, 30 days to 2026-10-18:

  | Model | 1 turn | 2 to 9 turns | 10 to 49 turns |
  |---|---|---|---|
  | Opus 5.5 | $0.14 | $0.31 | $1.39 |
  | Sonnet 5.5 | $0.07 | $0.16 | $0.60 |
  | Fable 5.1 | $0.34 | $1.05 | $3.73 |

- [Measured, one user, 66 sessions, median 29 turns] Median $4.08, p90
  $11.42, mean about $40: a very heavy tail.
- [Measured, one user, 38 sessions, Sonnet prices] Median $0.41, most
  $6.30.
- [Docs] High spend "usually traces back to long sessions that were never
  cleared or to Opus left as the default model"; agent teams use about 7x
  the tokens; `/clear` resets the session's cost.
- (Inference, weak) A short Opus session costs about $0.30 to $1.50; a
  long one, about 30 turns, $4 to $11. About 3 to 10 sessions an active
  day would fit the $13 average. The tail drives spend.

**The defaults: a guess per session, to satisfy the MVP.** Agreed with the
maintainer on 2026-12-18: **amber at $3 and red at $8 a session.** Not a
serious number, and not a gut feeling: napkin math from the figures above,
to be revisited once cost is tracked per day, after the MVP.

How it was reached:

1. **The day,** from Claude Code's docs: about $13 per active day on
   average, under $30 for 90% of developers.
2. **Sessions in a day,** a guess, since nothing published gives it:
   people often run 3 or 4 sessions at once and reset several times a day,
   and `/clear` starts a session's cost again from zero. About 4 at once
   times 3 resets is about 12 sessions a day.
3. **So a session:** $13 / 12 is about $1.10 on average; the 90th-percentile
   day, $30 / 12, about $2.50. OpenRouter's medians agree: $0.31 for an
   Opus session of 2 to 9 turns, $1.39 for 10 to 49.
4. **The steps:** amber at $3, about three times an average session and
   past the 90th-percentile day's share; red at $8, about seven times an
   average session and over a quarter of a 90th-percentile day in one
   session.

Weighed first: $5 and $15, from 3 to 10 sessions a day, which counted too
few sessions; $13 and $30, a whole day in one session, which would almost
never show; $10 and $25, and $6 and $12, from out-of-date figures. The
one-user figures, a $4 median and an $11 p90, describe long sessions, the
tail, not the norm.

Sources: [Claude Code expertise, Anthropic](https://anthropic.com/research/claude-code-expertise),
[METR transcript analysis](https://metr.org/notes/2026-02-17-exploratory-transcript-analysis-for-estimating-time-savings-from-coding-agents/),
[One heavy user](https://dev.to/alairjt/scaling-myself-processing-268-billion-tokens-in-46-days-with-claude-code-2c28),
[OpenRouter, Claude Code cost](https://openrouter.ai/blog/insights/claude-code-cost/),
[tokenscope](https://tokenscope.pages.dev/benchmark/),
[38 sessions](https://dev.to/lsvishaal/i-analyzed-38-claude-code-sessions-only-06-of-tokens-were-actual-code-output-56li),
[Manage costs effectively](https://code.claude.com/docs/en/costs).

## Ideas for later

- **Cost per day,** agreed with the maintainer on 2026-12-18 as what is
  needed after the MVP: a budget is thought of per day, not per session.
  Claude Code reports only the session's cost, so Luma HUD would add
  sessions up itself: saved state across sessions (ADR-0002), concurrent
  sessions, day boundaries and resumed sessions; or read Claude Code's
  transcripts, as some tools do.
- **Bursting:** spend rising fast, from the proposal's examples. Needs
  memory between updates (v0.8).
- **A gateway's spend limit,** as a usage-like window for accounts behind a
  gateway with a budget.
- **The API-price figure for subscribers,** off by default and clearly
  labelled as not their bill, as a learning aid (P18, to revisit).

## Agreed

| What | Agreed | Weighed |
|---|---|---|
| Usage and cost | Separate segment groups, cost in usage's place (SGR18) | One segment group for both |
| Cost for subscribers | Never, for the MVP (P18, SGR19) | Off by default, labelled |
| Always and relevant | Always: shown all the time on an account billed by use. Relevant: shown only once spending passes the warn amount | |
| Warn and critical | Amounts a person sets, `warn_over` and `critical_over`, in dollars; defaults $3 and $8 a session, a guess for the MVP, in *Sessions and their cost* | No color at all; $13 and $30, a whole day; $5 and $15; $10 and $25, $6 and $12, from out-of-date figures |
| Large amounts | No separator below $10,000, `$1234.56`; one from it, `$12,345.67`: four digits read easily, five do not | A separator always; no cents past $1,000 |
| Per session or per day | Per session for the MVP; per day after it | Per day in the MVP, which needs state across sessions |

## Names weighed

None yet.

## Open questions

None beyond the design's.

## Dead ends

None yet.
