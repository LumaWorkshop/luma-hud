# `group.context_overview` research

What was tried, measured or weighed for this segment group alone: evidence
and options, not the design, which is in its [design](design.md)
(ADR-0020). Research that applies to every segment group belongs in the
`research-*.md` documents in `docs/design/` instead.
**Draft, awaiting the maintainer's review.**

The gauge's glyphs and cells are in
[research-gauge.md](../../research-gauge.md). The sections from *What
context used is for* to *For the revisit* were moved here on 2026-12-18
from the research of the first design, before the pivot.

## Catalog rows

The rows of the [catalog](../../agent-session-data-catalog.md) considered
for this segment group. Research flows both ways: when this research sets
or corrects a value, update the catalog row and cite this document; when
the catalog's value is newer, update this table and cite the catalog.

| Catalog row | Value | Segment | Why |
|---|---|---|---|
| Context percentage | Core | `context.gauge`, `context.percent` | Without it, you keep going past the point where the model works well, and miss a bloated start |
| Context capacity | Medium | `context.tokens`, with the window | A percent means different things in different windows; matters for planning large work |
| Context input tokens | Undetermined | `context.tokens`, perhaps | Whether this field is the tokens context used counts, or the same figure v0.3 derives, is to check |
| Context remaining percentage | Excluded | None | Context used, inverted |
| Context composition | High | None | Takes a lot of room; a segment group of its own, if any |

## Two windows

Recorded on 2026-12-18, at the maintainer's request, so it is never
confused.

| Window | On a 1M model, by default | What it is |
|---|---|---|
| **The model's window** | 1M tokens | The most the model can hold |
| **The auto-compact window** | 400K tokens | Where Claude Code compacts, a buffer before its end, and what `used_percentage` measures against |

- **How to change the auto-compact window:** `/autocompact`, the
  environment variable `CLAUDE_CODE_AUTO_COMPACT_WINDOW`, or the setting
  `autoCompactWindow`, up to the model's window. Claude Code also
  compacts later on its own when the system prompt and tools pass about
  180K, or when resuming a conversation already past 400K. Details and
  sources under *Claude Code, current docs* below.
- **Why it matters:** most of a 1M model's window lies past the point
  where quality holds, and every turn resends the whole context, so the
  auto-compact window is where a session really ends for most people.
  Why Anthropic chose 400K is not recorded here; quality and cost fit
  the evidence, but are inference.
- **To check:** where compaction fires in the current Claude Code, against
  a captured session. Compaction near 100% of the percent has been seen
  in use, against the documented 92% on the 400K default; older versions
  of Claude Code compacted later, which may explain it.
- **Ideas raised by the maintainer, 2026-12-18:** the skill teaches the
  two windows (proposal, G10); `group.context_overview` always shows the
  auto-compact window's size; `group.model` may show the model's window,
  off by default (its research, *The model's window*).

**How the auto-compact window shows.** Agreed with the maintainer on
2026-12-18, for the MVP: tokens with the window, on by default,
`▓▓▓░░░░░ 42% 168K/400K`. Weighed, a window segment of its own after the
percent:

| Form | Look | Notes |
|---|---|---|
| A | `▓▓▓░░░░░ 42% of 400K` | Plain words; 7 columns more. To revisit if wanted |
| B | `▓▓▓░░░░░ 42%/400K` | Short, but mixes a percent and a size |
| C | `▓▓▓░░░░░ 42% (400K)` | Short; the parentheses read like effort's `(high)` |
| D | `▓▓▓░░░░░ 42% · 400K` | Short; a new glyph |

## What context used is for

Recorded 2026-12-17, from the maintainer. Compaction is a small part of why
context used matters:

1. **The baseline.** Context used before the first task shows how much the
   setup costs: the system prompt, CLAUDE.md, skills, MCP servers. A high
   start is a bloated setup, and something to fix.
2. **Usefulness drops before compaction.** Models and sessions become less
   reliable past some threshold well below the auto-compact point. The
   decision context used informs is *when to reset and start fresh*.
3. **Compaction is the fallback.** It is costly and less effective than
   resetting with a good memory system in place. Needing it often suggests
   sessions run too long.

**Consequences:**

- **The thresholds are compaction-oriented.** The placeholders, warn 70 and
  error 85 from claude-hud, aim at compaction, and Claude Code measures
  context used against the auto-compact threshold, not the full window
  (prior-art.md). If quality drops much earlier, warn belongs much lower,
  and perhaps the measure should be the full window instead.
- **The baseline may deserve its own signal**: context used at the first
  update of a session, shown or remembered.

**Evidence for the Claude 5 generation**, gathered 2026-12-17, because the Claude 4.6-era evidence below says little about Opus
5.5. It supersedes that evidence where it reaches; where it does not, the
older evidence is kept, marked, as a dead end on purpose.

**What exists.** Anthropic publishes no score at different context lengths
for Opus 5.5, Sonnet 5.5, Haiku 5.5 or Fable 5.1. The only measurements by
length for the generation:

*Context Arena, MRCR v2 with 8 needles* (retrieval and telling similar
items apart; not reasoning or coding). Opus 5 and Sonnet 5, the 5.0 models
before 5.5, so stand-ins. Reasoning at max. Bins in tokens, to 512K;
tokenizer and exact run date not stated (a mirror samples them in late
August 2026). From the site's data endpoint,
`contextarena.ai/api/leaderboard?needles=8`.

| Tokens | Opus 5 | Sonnet 5 | n |
|---|---|---|---|
| 4K–8K | 98.74 | 96.42 | 80 |
| 8K–16K | 99.93 | 94.91 | 80 |
| 16K–32K | 99.26 | 87.89 | 136 |
| 32K–64K | 99.95 | 68.04 | 85 |
| 64K–128K | 91.31 | 52.91 | 103 |
| 128K–256K | 65.64 | 52.22 | 141 |
| 256K–512K | 42.53 | 32.01 | 236 |

*OpenRouter's context-rot test* (December 2026): synthetic coding-agent
sessions with four planted facts to recall; Haiku 5.5, low effort, three
seeds per size, so 12 answers each. 27K: 12 of 12; 105K: 11; 405K: 9;
806K: 10. Too small to rely on, and not monotonic.

*Anthropic's system cards* report one long-context coding score each,
ProgramBench over episodes "up to the full 1M token window", with no
breakdown by length: Opus 5.5 91.2%, Fable 5.1 87.6%, Haiku 5.5 82.0%,
Sonnet 5.5 79.7%.

**Where each first drops below its short-context score**, the first bin
as the baseline:

| Benchmark, model | 5% lower | 10% lower | 20% lower |
|---|---|---|---|
| MRCR, Opus 5 | 64K–128K (91.31, −7.5%) | 128K–256K (65.64, −33.5%) | 128K–256K |
| MRCR, Sonnet 5 | 16K–32K (87.89, −8.8%) | 32K–64K (68.04, −29.4%) | 32K–64K |
| Agent recall, Haiku 5.5 | about 105K | about 405K | about 405K |

**What it says.** For an Opus-class Claude 5 model, hard retrieval holds
near its best to 64K and falls clearly somewhere from 64K to 256K; Sonnet
5 falls far sooner, from 16K to 64K. Retrieval likely overstates the drop
for coding: the ProgramBench scores, over sessions up to 1M, stay at 80%
to 91%. **No published data supports one token count for Opus 5.5**, or
any 5.5 model. Any number chosen from this is a lean, to retest when
Context Arena adds the 5.5 models.

**Claude Code, current docs.** On Opus 5.5 and other 1M models the
default auto-compact window, `auto`, is 400K, and compaction runs near
367K. It runs later when set with `/autocompact`,
`CLAUDE_CODE_AUTO_COMPACT_WINDOW` or `autoCompactWindow` (with 1M, near
967K), in a session whose system prompt and tools pass about 180K, when
resuming a conversation already past 400K, and in Claude Code before
v2.1.334. `used_percentage` is `total_input_tokens` as a share of the
auto-compact window. So the same token count reads very differently: 128K
is 32% of a 400K window and 13% of a 1M one.

**Anthropic's guidance** still gives no token count: "As token count
grows, accuracy and recall degrade, a phenomenon known as context rot";
"`/clear` between tasks is still worth doing, because a focused context
gets you better answers and costs less"; context is "a performance
gradient rather than a hard cliff".

**Dead ends:** Fiction.LiveBench is on hiatus, newest Claude Opus 4.6.
LongBench v2, NoLiMa, RULER, HELMET, LongCodeBench and third-party
GraphWalks have no Claude 5 results. Chroma's report is still July 2025.
Single-score evaluations, such as Artificial Analysis's MLCR and AA-LCR,
give no breakdown by length.

Sources: [Context Arena](https://contextarena.ai/),
[OpenRouter context rot](https://openrouter.ai/blog/tutorials/context-rot/),
[Opus 5.5 announcement and system card](https://www.anthropic.com/news/claude-opus-5-5),
[Sonnet 5.5 system card](https://www.anthropic.com/claude-sonnet-5-5-system-card),
[Haiku 5.5 system card](https://www.anthropic.com/claude-haiku-5-5-system-card),
[Fable 5.1 system card](https://www.anthropic.com/claude-fable-5-1-mythos-5-1-system-card),
[Model configuration](https://code.claude.com/docs/en/model-config.md),
[Status line](https://code.claude.com/docs/en/statusline.md),
[Best practices](https://code.claude.com/docs/en/best-practices.md),
[Context windows](https://platform.claude.com/docs/en/build-with-claude/context-windows),
[Effective context engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents).

**Superseded where the above reaches: the Claude 4.6-era evidence**,
gathered 2026-12-17 from published evaluations and vendor
documentation. [M] measured; [G] guidance.

- **Quality falls as context grows, with no cliff at a fixed share of the
  window.** [M] Chroma's *Context Rot* (July 2025, 18 models): every model
  loses reliability with length, unevenly; focused prompts of about 300
  tokens beat full prompts of about 113K for every model. NoLiMa (2025):
  at 32K tokens, 11 of 13 models score below half their short-context
  score on retrieval without literal overlap. Du et al. (2025): 14 to 85
  percent drops within the claimed window, including code (HumanEval),
  even with whitespace padding. RULER: many models claiming 128K to 1M are
  effective only to 16K to 64K.
- **Current frontier models hold longer on retrieval, then bend.** [M]
  Opus 4.6 about 93% at 256K and 76% at 1M on 8-needle MRCR; Sonnet 4.6
  about 90% and 66%; GPT-5.4 slides to about 79% by 128K to 256K, then
  falls hard. Reasoning and multi-turn reliability likely drop earlier than
  retrieval; no current-model measurement was found.
- **Multi-turn hurts on its own.** [M] Laban et al. (2025, 15 models): an
  average 39% drop from single-turn to multi-turn, from models committing
  early to wrong assumptions.
- **Agentic coding runs that succeed stay short.** [M] On SWE-bench with
  small models, successful runs typically stay under 20K to 30K tokens.
  Correlation, small models only.
- **Measured in absolute tokens, not share of the window.** Every benchmark
  reports at fixed token counts, and the same window size behaves very
  differently across models.
- **Anthropic's guidance agrees.** [G] "As token count grows, accuracy and
  recall degrade, a phenomenon known as context rot" (Claude API docs).
  "The model is at its least intelligent point when compacting"; "when you
  start a new task, you should also start a new session" (Claude Code
  session management article, April 2026). Best practices now favor
  `/clear` between tasks for focus and cost.
- **The baseline.** [M, illustrative] Claude Code's documented example uses
  about 7,850 tokens before the first prompt; real `/context` readings show
  about 20K, and heavy MCP setups add tens of thousands, past 80K in one
  report. About 8K to 25K is normal.
- **How `used_percentage` is computed.** [Docs] Input tokens from the last
  response as a percentage of the auto-compact window, or of the full
  window when auto-compact is off. On current 1M models the default
  auto-compact window is 400K, and compaction runs at about 367K. So the
  placeholder 70% is already about 280K tokens.

Sources: [Context Rot](https://www.trychroma.com/research/context-rot),
[NoLiMa](https://arxiv.org/abs/2502.05167),
[RULER](https://github.com/nvidia/RULER),
[Context length alone hurts](https://arxiv.org/abs/2510.05381),
[Lost in multi-turn](https://arxiv.org/abs/2505.06120),
[Agentic bug fixing](https://arxiv.org/abs/2602.16069),
[Claude Opus 4.6](https://www.anthropic.com/news/claude-opus-4-6),
[Effective context engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents),
[Context windows](https://platform.claude.com/docs/en/build-with-claude/context-windows),
[Session management and 1M context](https://claude.com/resources/articles/using-claude-code-session-management-and-1m-context),
[Best practices](https://code.claude.com/docs/en/best-practices.md),
[Context window](https://code.claude.com/docs/en/context-window.md),
[Status line](https://code.claude.com/docs/en/statusline.md),
[Model configuration](https://code.claude.com/docs/en/model-config.md).
No study measures quality against tokens for the newest Claude models or
for real Claude Code sessions; uncertainty is high.

> **Review this evidence; it will change.** As of 2026-12-17. Review it
> when a new model generation ships, when new long-context evaluations are
> published, or when Claude Code changes how `used_percentage` or
> auto-compact work. Whoever reviews it updates *Last reviewed*, and
> challenges the numbers below against what is then known.
>
> **Last reviewed:** 2026-12-17, for the Claude 5 generation: thin for
> the 5.5 models; retest when Context Arena adds them.

### The goal for context used's colors

Agreed with the maintainer on 2026-12-17. The numbers below serve it and
may change without changing it.

- **Yellow: the session has started to degrade.** The model is past the
  point where it works at its best. Think about wrapping up the task and
  starting fresh with a good memory in place.
- **Red: compaction is close; wrap up now.** Early enough that there is
  plenty of room to finish, save notes and reset before compaction is
  forced.
- **The same meaning on every window size.** Yellow follows where quality
  slides, which is in tokens; red follows the compaction point, which is a
  share of the auto-compact window. Both adjust when the window or the
  auto-compact setting changes.

### Agreed numbers

- **Yellow where the model family's measured quality has fallen by a
  tenth**: 128K tokens for Opus, 32K for Sonnet, from Context Arena's MRCR
  results for Opus 5 and Sonnet 5 (*Evidence for the Claude 5 generation*
  above). Haiku, Fable and any other family take the Opus number: Haiku
  5.5's only data is anecdotal, and Fable has none. Agreed with the
  maintainer on 2026-12-17, to try and see; a 10% drop means the score
  is a tenth below the model's short-context score, not 10% of the window
  used. On a 200K window Opus's yellow would come just after red, so red
  takes over; every Claude 5 model has a 1M window.
- **Being tried from 2026-12-17, for a few days.** On a 1M auto-compact
  window yellow comes at 13%, so it can be on for most of a session. A
  color that is always on carries no information, so the test is whether
  yellow changes what is done: **when it appears, is the session reset at
  the next break?** If so, it is rarely on for long. If not, it is noise,
  and the alternatives are:

  | What yellow could mean | On a 1M window |
  |---|---|
  | Quality has measurably dropped (v4) | from 13% |
  | Reset now: a firmer point, such as a third lower | Opus about 256K, 26% |
  | Nothing on large windows: red only, near compaction | red near 87% |
  | A one-time note from `doctor` about the window size instead of a color | plain until red |
- *Superseded:* yellow at 120K tokens, or half the
  auto-compact window, whichever came first. 120K was a judgment between
  older studies; the half-window cap was a design choice with no data.
- **Red** when fewer than 40K tokens, or 10% of the auto-compact window,
  whichever is larger, remain before compaction.
- **The auto-compact window is derived**, not configured: tokens used
  divided by `used_percentage`. Compaction fires a buffer below it, about
  33K on the 400K default. *Assumed:* the same buffer on a 200K window,
  which puts compaction near 167K; not documented.

What the gauge shows at each point that matters. Shows is Claude Code's
context percentage, the share of the auto-compact window. Cells fill by
whole steps, rounding down.

```
1M model, default (400K auto-compact)
                                      tokens  shows   5 cells   6 cells    8 cells     10 cells
  baseline, typical start                20K     5%   ░░░░░     ░░░░░░     ░░░░░░░░    ░░░░░░░░░░
  older models halve on hard tasks       32K     8%   ░░░░░     ░░░░░░     ░░░░░░░░    ░░░░░░░░░░
  yellow: starts sliding                120K    30%   ▓░░░░     ▓░░░░░     ▓▓░░░░░░    ▓▓▓░░░░░░░
  red: time to wrap up                  327K    82%   ▓▓▓▓░     ▓▓▓▓░░     ▓▓▓▓▓▓░░    ▓▓▓▓▓▓▓▓░░
  compaction fires                      367K    92%   ▓▓▓▓░     ▓▓▓▓▓░     ▓▓▓▓▓▓▓░    ▓▓▓▓▓▓▓▓▓░

200K model
  baseline, typical start                20K    10%   ░░░░░     ░░░░░░     ░░░░░░░░    ▓░░░░░░░░░
  older models halve on hard tasks       32K    16%   ░░░░░     ░░░░░░     ▓░░░░░░░    ▓░░░░░░░░░
  yellow: starts sliding                100K    50%   ▓▓░░░     ▓▓▓░░░     ▓▓▓▓░░░░    ▓▓▓▓▓░░░░░
  red: time to wrap up                  127K    64%   ▓▓▓░░     ▓▓▓░░░     ▓▓▓▓▓░░░    ▓▓▓▓▓▓░░░░
  compaction fires                      167K    84%   ▓▓▓▓░     ▓▓▓▓▓░     ▓▓▓▓▓▓░░    ▓▓▓▓▓▓▓▓░░

1M model, auto-compact set to 1M
  baseline, typical start                20K     2%   ░░░░░     ░░░░░░     ░░░░░░░░    ░░░░░░░░░░
  yellow: starts sliding                120K    12%   ░░░░░     ░░░░░░     ░░░░░░░░    ▓░░░░░░░░░
  red: time to wrap up                  867K    87%   ▓▓▓▓░     ▓▓▓▓▓░     ▓▓▓▓▓▓░░    ▓▓▓▓▓▓▓▓░░
  compaction fires                      967K    97%   ▓▓▓▓░     ▓▓▓▓▓░     ▓▓▓▓▓▓▓░    ▓▓▓▓▓▓▓▓▓░
```

- **Color carries the warning, not the fill.** Yellow can show with one
  cell filled, or none: the session degrades while the window is mostly
  empty. The fill cannot carry this, since degradation sits at a different
  fill on every window size.
- **On a 200K model, degradation and compaction are close together**, so
  yellow and red are too: the colors report that rather than hide it.
- **Compaction never shows a full gauge**: it fires before 100%.
- **Cells:** eight is the smallest count that visibly moves between every
  point that matters on every window size; five cannot tell 82% from 92%.
  Six sits between. **Chosen for v0.1: eight**, shade on shade, to
  revisit once real lines have been used for a while.

### For the revisit: models, names and the unknown

Recorded on 2026-12-17, while designing v0.3's settings. The maintainer
expects to revisit how yellow and red work for context, so these are
gathered here, **not settled**, so nothing is overlooked then. Settled
parts are marked.

**Model data and overrides.** *Settled for v0.3* in
[research-settings.md](../../research-settings.md), S11: per-model numbers
are data in code, `internal/config/models.go`, each citing its source;
a person can override them in `config.toml` as `[models.<name>]`, but
almost never will.

**A model's name is its id, normalized.** *Settled*, S11. Lowercase; the
routing prefix a cloud or gateway adds removed; date and build suffixes
removed; dots as hyphens. The longest prefix wins, so
`claude-opus-6-0` tries `claude-opus-6-0`, `claude-opus-6`, `claude-opus`,
`claude`, then the plain default.

**A bug this found, fixed for v0.2.x.** v0.2 read the family only from
ids starting `claude-`, so Claude through Bedrock
(`us.anthropic.claude-sonnet-4-5-20250929-v1:0`) had no family: Sonnet
there turned yellow at Opus's 128K, not 32K, and showed no version.

**Two kinds of model the table does not have:**

| Kind | Example | What it gets today |
|---|---|---|
| Known, not measured | Haiku, Fable | Opus's number, by falling through |
| Not recognized | A Claude model released after this version of Luma HUD; `gpt-5-1-codex`; a model from Hugging Face served locally | The plain default, 128K |

What a line looks like then:

```
Nova 1 (high) ▓▓░░░░░░ 34%           a new Claude family, Luma HUD not yet updated
qwen3-coder:30b ▓░░░░░░░ 18%         a Hugging Face model through Ollama
```

The name, gauge and percent work for any model. Red works for any model
whose window size the harness reports correctly. Only yellow is a guess.

**Open, for the revisit:**

1. **Yellow for a model nobody knows.** Options weighed, none chosen:

   | | Yellow at | Honest? | Useful? |
   |---|---|---|---|
   | The plain default, 128K (an agent's lean) | 128K | A guess | Still prompts a reset |
   | None; red only near compaction | never | Yes: no data, no claim | Loses the signal |
   | A lower, cautious default | about 64K | A guess | Sooner, may nag on strong models |

2. **Known but unmeasured families**, Haiku and Fable, could get entries
   of their own in the model table, each saying it borrows Opus's number
   and why, so the borrowing is written down rather than a fall-through.
3. **A vendor-level entry**, `claude`, so a new Claude family gets a
   number chosen for Claude models rather than the general guess. Tiers:
   model, family, vendor, plain default.
4. **Red may be wrong for models the harness does not know.** Red depends
   on the window size the harness reports. A harness reaching a model
   through a gateway may report a default size rather than the real one.
   Unverified for Claude Code; if so, red comes at the wrong time and
   Luma HUD cannot tell.
5. **Display names.** A harness may send only the raw id for a model it
   does not know, so the line shows `qwen3-coder:30b`. Whether to tidy it,
   or show it as given, is open.
6. **The rule misses `:`**, which Ollama tags use, `qwen3-coder:30b`, and
   which TOML keys cannot hold. It should become a hyphen, as dots do.
7. **The debug log could note an unrecognized model**, so the first person
   to use one shows what the table lacks.
8. **How a person finds a model's name** to override it: `hud debug
   status` could show it, or the settings reference could carry examples.
9. **One normalizer for every harness.** Most of an id's shape comes from
   how the model was reached, not which harness asked: a Bedrock id looks
   the same anywhere. Options weighed, none chosen:

   | | How | Fits ADR-0009? |
   |---|---|---|
   | Each harness writes its own | Copied per harness; drifts | Yes |
   | One shared rule (an agent's lean) | `snapshot.ModelKey(id)` beside the normalized snapshot; every harness fills a `Snapshot.ModelKey` field with it, after stripping its own quirks such as `[1m]`; one table of test ids every harness runs; `ModelFamily` goes | Yes: `snapshot` is already the shared contract |
   | A `Harness` interface method | Written now | No: ADR-0009 waits for two real harnesses |

   Where to record it once chosen, a new record or a line in ADR-0009, is
   the maintainer's call.

## Agreed

With the maintainer, on 2026-12-18.

| What | Agreed | Weighed |
|---|---|---|
| The percent by default | Off: the gauge, then tokens of the auto-compact window, `▓▓▓░░░░░ 168K/400K`, the tokens used carrying the color. The maintainer's look for the balanced preset, the starting point, on 2026-12-19; this answers the roadmap's *To revisit* on whether tokens read better than the percent by default, raised the day before | The percent and tokens both, `42% 168K/400K`, v1's default; the percent alone, now the minimal preset's |
| Where warn and critical show | Each segment's color is a choice of its own: the percent colored by default, the gauge not. Turning the percent off leaves the gauge plain unless the person asks for color on it, which most find distracting and some may want | The gauge always colored; the gauge colored only when shown alone, which a segment cannot know (ADR-0019); `style.reach`, one setting for value or segment |
| Which level is colored by default | Warn and critical, both about compaction: amber with room to finish the task at hand, red with room to save the context to disk. First agreed as critical only the same day, while warn meant past its best | Critical only; warn as past its best, as v0.2 to v0.3 shipped |
| Two numbers both red | `<segment>.color_unless_shown`, a list of segments: while one of them is shown, this segment takes no color. Tokens default to `[context.percent]`; every other default is empty. It may list only segments of the same segment group; the renderer applies it, and the segment never learns which are shown (ADR-0019). Named by the maintainer; `color_unless_showing` weighed, `shown` kept to match the project's word for a segment on the line. The percent carries the color whenever it is shown, whichever is the default: it is shorter than tokens, so less of the line is colored | The agent setting tokens' color when the percent goes; a rule hidden in the design; a count of how many segments are colored, which hides which; `color_unless_present`, since "present" could read as the value existing |
| Past its best | Off the ladder: a segment of its own, after the MVP (SGR9). True early in most sessions, so it gives little to act on as a color; kept for someone new, for whom it teaches how context degrades | Ticked by default; an unticked option on context's segments; removed |
| Compaction coming and close | The ladder: warn at 100K left, critical at 40K, as `context.thresholds.warn_margin` and `critical_margin`, chosen by the maintainer: the plain word for room kept back from a limit, as in a safety margin. v0.3's `wrap_up_tokens` becomes `critical_margin`; `wrap_up_share` goes. `five_hour.pace.critical_margin` is to be renamed with usage's design, so the word means one thing. Names weighed: `runway`, chosen first the same day, better to talk with than to configure; `left`, which may read as left and right; `remaining`, against the glossary's used, never remaining; `before`, which reads as the first 100K; `within`, unclear; `countdown`, `clearance`, `notice`, `lead_time` and others. The margins: fixed, the same on every model and window. Agreed with the maintainer on 2026-12-18 as good enough for the MVP, on the research in *Compaction close: tokens or a share* and *Late in a session*: about twice what finishing a task and saving context are estimated to need. Measured from Luma HUD's logs after the MVP | A share of the window, which fails on large windows; a table per model |
| Compaction close | Ticked by default, and very useful. Red should come early enough to leave turns to wrap up, so nothing worth saving is compacted away | |
| Before the first response | The empty gauge shows; the percent, tokens and window hold their places as blank space, chosen by the maintainer: no placeholder to read, and no jump when the numbers arrive. First agreed with tokens and window hidden, the same day. With tokens shown alone, context is blank space until then | `--K`, and `--K/--K`, which look ridiculous; `--%`, shipped in v0.2 and v0.3, standard but disliked; `…`, which also marks a cut; `...`; the empty gauge alone, or nothing, which make the line jump; finding the window another way |
| Tokens and the window | Two segments, `context.tokens` and `context.window`, joined by `/`, so color can reach the tokens used alone. Defaults, each a setting: the percent carries the color when shown; tokens, when colored, color only the number used; both color only when critical | One segment, `168K/400K`, all one color; `context.tokens.with_window`, which the split replaces |
| How large numbers are written | Each number in thousands below a million and in millions from one: `168K/1.0M` for most of a session on a 1M window, `1.0M/1.0M` at its end. The best practice; the top number moves and is read, the bottom one does not. First agreed with tokens always in thousands, `1000K/1.0M`, changed the same day. No setting | Always thousands, `1000K/1000K`; switching both to millions, `1.0M/1.0M`; a setting, `context.tokens.millions`, `never` or `auto` |
| Tokens' window | The auto-compact window, as the percent: `168K/400K`, on by default | The model's window, `168K/1000K`, a number compaction never reaches by default |
| How the auto-compact window is known | Claude Code does not send it, and sends `used_percentage` as a whole number, so tokens over that share can be a tenth off early in a session: 21K at 5% gives 420K, 23K at 6% gives 383K, for a window that is 400K throughout. So the window is taken as a likely size when one lies within what the rounding allows: the model's full window, 200K, 400K or 1M no larger than it, or `CLAUDE_CODE_AUTO_COMPACT_WINDOW` when set; otherwise the figure worked out. Agreed with the maintainer on 2026-12-18, to revisit after the MVP for a way that needs no guess | Worked out alone, which wobbles; reading `autoCompactWindow` from Claude Code's settings files on every update, which costs reads, depends on Claude Code's rules, and may miss `/autocompact` |
| The setting | `<segment>.color_when`, a list: `critical`; `warn`, which brings `critical` with it, as a log level does; and `unknown`, apart from that ladder. `[]` never colors. Defaults: the percent and tokens `["critical"]`, the gauge `[]`. First agreed as one level, `never`, `critical` or `warn`; made a list the same day, once unknown proved a state of its own, not a severity. Later, not in the MVP: `normal`, perhaps blue, below `warn`, to color a segment all the time, and `success`, perhaps green | `color`, on or off, then `off`, `critical`, `warn`, which did not say whether `critical` meant always or only then; `color_from`, matching `effort_expensive_from`; `color_level`, `color_min_level`, `color_when_at_least`; values spelled out, `critical-only` and `warning-and-critical`, or `warn-or-critical`; two switches, `color_critical` and `color_warning`, which allow warn without critical; `late` and `early` |

## Compaction close: tokens or a share

Researched on 2026-12-18, fresh from the web, at the maintainer's request:
whether *compaction close* should trigger at a fixed number of tokens
left, or a share of the window; whether per model; and whether caching
matters.

**What it says:**

- **A turn's size is set by what it reads and writes,** not by the window
  or how full it is. Nothing found ties growth per turn to window size.
  (Inference, from the evidence below.)
- **Claude Code's own buffer is fixed:** compaction runs at about 367K on
  the 400K `auto` window and about 967K at `/autocompact 1M`, the same 33K
  gap. [Docs] A third-party reading of the source splits it into a 13K
  buffer and a 20K reserve for the summary. [Unofficial]
- **What fills a turn:** file reads, tool output, replies. The docs'
  sample steps: a file read 2.4K, a search 600, test output 1.2K, an
  analysis 800. [Docs] Tool output is about 84% of an average SWE-agent
  turn. [Measured]
- **The tail is set by per-call caps:** Bash output to about 30,000
  characters, roughly 7.5K to 10K tokens; an MCP result over 25K tokens
  goes to a file; a Read is capped at 25K tokens [Unofficial]. One turn
  can make several calls.
- **One measurement:** across about 665K steps, a step that grew context
  added 1,856 tokens on average on Claude. No median or tail. [Measured,
  unreviewed]
- **A wrap-up is small:** the docs' sample, `git status`, a commit and a
  summary, takes about 1.2K, plus any notes written. [Docs]
- **Per model:** only the compaction point differs by model, and the
  percent already reads it. Newer models keep earlier thinking in context
  (Opus 4.5 and later, Sonnet 4.6 and later, Haiku 5.5, Fable), so heavy
  turns can be larger; higher effort spends more tokens. [Docs] That
  argues for a slightly larger fixed margin, not a table per model.
  (Inference)
- **Caching** changes cost and speed, not what counts toward context or
  the compaction point. A cold cache, after a break longer than its
  lifetime, makes the summary request cost the most: 1 hour for a
  subscription's main conversation, 5 minutes with an API key. [Docs] It
  argues for warning early enough to wrap up and compact on purpose, not
  for a different threshold.
- **A share fails across windows:** 10% is 40K on a 400K window and 97K on
  a 1M one, for the same last turn.

**Unknown:** a published median or tail for tokens per turn; whether
growth per turn changes as context fills; how cached tokens weigh against
subscription limits.

Sources: [Model configuration](https://code.claude.com/docs/en/model-config),
[Context window](https://code.claude.com/docs/en/context-window),
[Tools reference](https://code.claude.com/docs/en/tools-reference),
[MCP](https://code.claude.com/docs/en/mcp),
[Prompt caching](https://code.claude.com/docs/en/prompt-caching),
[Extended thinking](https://platform.claude.com/docs/en/build-with-claude/thinking),
[Claude Code autocompact, a third-party reading](https://manavgup.github.io/shipai/deep-dives/claude-code/06-context-autocompact.html),
[Token limits, third-party](https://www.morphllm.com/claude-code-token-limit),
[Total input growth, TraceLab](https://tracelab.cs.washington.edu/exp/session/total_input_growth),
[SWE-agent turn composition](https://arxiv.org/html/2508.21433v3).

## Late in a session

Researched on 2026-12-18, fresh from the web, at the maintainer's request:
how much a step adds near the end of a session, not on average.

**What it says:** late steps add no more than average, slightly less, with
a thinner tail. A *step* is one model call, such as a tool call and its
result; a person's turn is often many steps.

| Context already used | Mean per step | p50 | p90 | p99 |
|---|---|---|---|---|
| 32K to 64K | 2.8K | 951 | 5.3K | 27.3K |
| 64K to 128K | 1.6K | 793 | 3.7K | 12.8K |
| 128K to 256K | 1.4K | 710 | 3.2K | 10.1K |
| Over 256K | 1.4K | 762 | 3.1K | 8.8K |

[Measured] TraceLab, Claude, tokens appended per step by prefix; it
counts cache misses too, so it slightly overstates growth.

- [Measured] Over all steps, over 90% append under 1K, but more than 70%
  of all appended tokens come from steps of 10K or more. Output per step:
  p50 252, p99 6.6K.
- [Measured] 4.4% of Claude sessions compact at least once; 67% of
  compactions are started by the tool, not the person.
- [Measured] SWE-agent and OpenHands: tool results per turn p50 118 to 286,
  p99 4.3K to 6.2K; longer runs have smaller results, not larger.
- [Unofficial] Claude Code reserves 20K for the compaction summary, whose
  p99.99 is about 17K, and keeps a 13K buffer for the current turn.
- (Inference) Finishing a task, 10 to 20 steps at about 1.4K plus one 10K
  spike, takes about 25K to 40K. A handover note, status and commit, a few
  steps plus up to about 6.5K of output, about 10K to 20K.

**Unknown:** growth in the last steps before compaction itself; whether
sessions that compact grow faster; a measured size for finishing a task or
writing a handover. TraceLab's data could answer the first.

Sources: [TraceLab paper](https://tracelab.cs.washington.edu/paper.pdf),
[TraceLab growth](https://tracelab.cs.washington.edu/exp/session/total_input_growth),
[TraceLab compaction](https://tracelab.cs.washington.edu/exp/session/session_compaction_counts/),
[TraceLab data](https://github.com/uw-syfi/TraceLab),
[TurnCost](https://arxiv.org/html/2610.15093),
[Test-driven repair trajectories](https://arxiv.org/pdf/2506.18824),
[The 13K buffer, an issue](https://claudeissues.com/issue/12004-bug-why-is-the-13k-buffer-nx1-13000-needed-in-the-autocompact-threshold-calculat),
[Claude Code autocompact, a third-party reading](https://manavgup.github.io/shipai/deep-dives/claude-code/06-context-autocompact.html).

## Ideas for later

- **A degradation segment** (SGR9), raised by the maintainer on
  2026-12-18, in one of two forms: *is the model degraded*, yes or no, as
  one mark; or *how degraded*, as a percent, a score out of ten, or
  percentage points below the model's best, such as `-1` or `-10`. Not yet
  designed; the measured quality drops by model, in *Agreed numbers*, are
  where its scale would come from.
- **A one-character mark for past its best,** in place of color, raised by
  the maintainer on 2026-12-18: a signal that takes one column and adds no
  color. Needs a form that works without a special font (R4). Not yet
  designed.
- **A zoned gauge,** raised by the maintainer on 2026-12-18: each cell has a
  fixed color by its position, green, then green-yellow, then yellow, then
  red, mapped from the model's thresholds in tokens; filling reveals the
  colors, empty cells very muted, filled ones less so. Needs per-cell color
  in the renderer, a "slightly degraded" threshold, and the plain gauge
  under no color. Opt-in and after the MVP, given R5 and SGR3. On a 1M
  window most cells fall in the yellow and red zones, which is accurate
  but may alarm.

## Conditions weighed

Not added in v1 of the design: *before the first task*, for a bloated
start, which context used already shows; *just compacted*, which needs
memory between updates.

## Open questions

None beyond the design's.

## Dead ends

None yet.
