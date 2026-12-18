# `slim.core` research

What was tried, measured or weighed for this view alone, including dead
ends. Research that applies to every view belongs in the `research-*.md`
documents in `docs/design/` instead.
**Draft, awaiting the maintainer's review.**

The candidates for this view, scored segment by segment, are in
[research-hud.md](../../research-hud.md). Phase 2 uses each for days and
decides by record.

## Catalog rows

The rows of the [agent-session-data-catalog.md](../../agent-session-data-catalog.md) considered
for this view. Research flows both ways: when this research sets or
corrects a rating, update the catalog row and cite this document; when the
catalog's rating is newer, update this table and cite the catalog.

Ratings set in the catalog on 2026-12-17 from this research and the view's mockup; see its *Why these ratings* lists. Project and worktree remain Undetermined.

| Catalog row | Slim | Full | In this view | Why |
|---|---|---|---|---|
| Model and version | Essential | Essential | Yes | Without it, the wrong model for the job wastes tokens or gives work to redo |
| Reasoning effort | Essential | Essential | Yes | Without it, max effort burns tokens on simple edits; low effort gives shallow work |
| Context percentage | Essential | Essential | Yes | Without it, you keep going past the point where the model works well, and miss a bloated start |
| 5-hour usage | Essential | Essential | Yes | Without it, you hit the limit mid-task and are locked out until reset |
| 7-day usage | Conditional | High | Candidate | Only worth showing when off pace |
| Git branch | High | Essential | Candidate | Wanted, last on the line; needs Git, phase 3, or `worktree.branch` in a harness worktree |
| Worktree | Undetermined | Undetermined | After the MVP | With branch, when a worktree is in play; options in *Worktree with branch* |
| Worktree branch | Undetermined | Undetermined | After the MVP | The branch inside a harness worktree, native |
| Estimated API cost | Conditional | High | Yes | In the five-hour window's place on API-key accounts only |
| Project/repository | Undetermined | Undetermined | Candidate | Before branch, capped at 16; live in research-hud.md |

## How the five-hour window is labelled

Weighed on 2026-12-17. **Leaning `5h 37%`**: the maintainer's best guess,
not a firm decision. The other top candidates were `5h: 37%` and
`5h (37%)`; R3's test can still overturn the lean.

```
Opus 4.5 (high) ▓▓░░░ 42% | 5h 37%
Opus 4.5 (high) ▓▓░░░ 42% | 5h: 37%
Opus 4.5 (high) ▓▓░░░ 42% | 5h=37%
Opus 4.5 (high) ▓▓░░░ 42% | 5h (37%)
Opus 4.5 (high) ▓▓░░░ 42% | 37% 5h
```

| Form | At a glance | Against |
|---|---|---|
| `5h 37%` | Reads as one chunk, label then value. The convention prior-art.md found across independent tools, so many people already read it without thinking. | Relies on that convention. A newcomer might pause on "5h". |
| `5h: 37%` | Most explicit: the colon says "label". | One more column. Slightly busier, and the only colon on the line. |
| `5h=37%` | | Reads as code or a setting. |
| `5h (37%)` | | Clashes with `(high)`, where parentheses already mean "detail about the thing before". |
| `37% 5h` | Value first. | Unusual. Next to `42%` with no label, it is ambiguous which label goes with which number. |

With every form, "5h" can be read as *five hours left* rather than *the
five-hour window*. No punctuation fixes that; it is a convention learned
once, and a full view can spell out "5-hour window". R3's test, someone new
reading the line in two seconds, is the way to choose among the top three.

## The branch segment

Weighed on 2026-12-17. Branch goes last, so a long name only ever pushes
itself off the line. It arrives with Git in phase 3; inside a worktree the
harness made, `worktree.branch` is native and needs no Git.

**Chosen for the first version:** the name with `*` when there are
uncommitted changes; long names cut to 30 columns by default, the cap a
setting, by the rule in *Truncating long branch names* below.

### What it shows

```
Opus 4.5 (high) ▓▓░░░ 42% | 5h 37% | main                name only
Opus 4.5 (high) ▓▓░░░ 42% | 5h 37% | main*               name, * when there are uncommitted changes
Opus 4.5 (high) ▓▓░░░ 42% | 5h 37% | main* ↑2            plus commits ahead of the remote
Opus 4.5 (high) ▓▓░░░ 42% | 5h 37% | main* ↑2↓1          plus ahead and behind
```

| Option | Cost to collect | Note |
|---|---|---|
| Name only | Reads one file. Instant. | |
| `*` when dirty | Runs `git status`. Fast in small repositories; seconds in huge ones. | The deadline protects the line: when too slow, the `*` does not show. In a huge repository it may rarely show. **Chosen**, with the name. |
| Ahead and behind | Fast, from local refs. | "Behind" is only as fresh as the last `git fetch`; Luma HUD never fetches (R10). A candidate for `full.git`. |

### Long branch names

For `feature/LUMA-1234-make-the-gauge-adapt`:

```
… | 5h 37% | feature/LUMA-1234-make-the-gauge-adapt     no cap (38 columns)
… | 5h 37% | feature/LUMA-1234-make…                    keep the start, cap 24 (an early option)
… | 5h 37% | feature/…-the-gauge-adapt                  cut the middle
… | 5h 37% | LUMA-1234-make-the-gauge-adapt             drop the prefix before the last /
```

Cut at 30 columns by default; the cap is configurable. Since branch is
last, even no cap only pushes branch itself off the edge, but a cap keeps
the line predictable. Which part to keep is the next section.

### Truncating long branch names

Analysed on 2026-12-17. The question: when a branch name is longer than
its cap, which part is most useful to keep?

**Where the distinguishing part sits.** Each style fails a different cut,
at 24 columns, the stress-test width; the default cap is 30:

| Style | Example (length) | Cut the end | Cut the middle |
|---|---|---|---|
| Type, ticket, description | `feature/LUMA-1234-make-the-gauge-adapt` (38) | `feature/LUMA-1234-make-…` keeps the ticket | `feature/LUM…-gauge-adapt` loses the ticket |
| Person, description | `jdoe/gauge-adapt-for-narrow-terminals` (37) | `jdoe/gauge-adapt-for-na…` | `jdoe/gauge-…ow-terminals` |
| Agent-made, unique suffix | `claude/fix-render-deadline-a1b2c3` (33) | `claude/fix-render-deadl…` loses the suffix that tells parallel agents apart | `claude/fix-…dline-a1b2c3` |
| Bot | `dependabot/npm_and_yarn/lodash-4.17.21` (38) | `dependabot/npm_and_yarn…`, useless | `dependabot/…dash-4.17.21` |
| Ticket only | `LUMA-1234-make-the-gauge-adapt` (30) | `LUMA-1234-make-the-gaug…` | `LUMA-1234-m…-gauge-adapt` |

The examples are invented to show each style. The real defaults of agent
tools and bots are under *Evidence* below.

- **The start is often a shared prefix** (`feature/`, a person's name,
  `claude/`, `dependabot/`) carrying little information.
- **The end often tells branches apart**: a unique suffix, a package, the
  last words of the description. This matters most for parallel agents in
  worktrees.
- **The middle cut's weakness** is a ticket number just after a long
  prefix.

**The rule**, agreed with the maintainer on 2026-12-17 as good enough for
now:

1. **Cut the middle.** Keep the start and the end, with `…` between. It
   keeps agent suffixes, dependency names and the last words of a
   description, which the end cut loses.
2. **Never cut through the first Jira-style key.** If the middle cut would
   split it, the cut moves to just after the key. If the key sits too far
   right, what comes before it is dropped behind a leading `…`; on a very
   long name, a second `…` follows the key. Upper or lower case counts:
   people often lowercase branch names. Only the first key is protected.
   The pattern is under *The key pattern* below.
3. **The cap is 30 columns by default for now**, and configurable. With a
   five-cell gauge, 30 was the largest that fit R2's 76 in `slim.core`'s
   longest state: 40 columns, the separator, 30 for branch and 1 for `*`.
   With the eight-cell gauge chosen for v0.1, the longest state is 43, so
   29 fits; the cap is to revisit with branch in v0.2. It is a starting
   point, not settled: the default may change once branch is used for real,
   or when other segments join `slim.core` and take some of the room.
   **Superseded, agreed with the maintainer:** branch takes the
   room the terminal leaves, `COLUMNS` minus four minus what comes before
   it, up to 50 columns. The 76 behind 30 and 29 came from an 80-column
   terminal an agent assumed, never a stated need; and Claude Code cuts an
   overlong line at its end with `…`, which would lose the end the middle
   cut keeps. An 80-column terminal now leaves branch 36 columns in the
   standard line, 29 in the longest.

**Examples at 24 columns.** A stress test, not the default: **the default
cap is 30.** 24 is deliberately shorter, to see the worst the rule does. At
30 the same names keep more of their middle. Varied on purpose: keys at the
start, middle and end, no prefix, underscores, dates, several keys, agent
and bot names.

```
add-retry-logic-to-the-webhook-consumer-PAY-4471                     → add-retry-l…mer-PAY-4471
refactor_the_whole_render_pipeline_LUMA-88                           → refactor_th…line_LUMA-88
fix-login-redirect-loop-when-session-expires                         → fix-login-r…sion-expires
update-readme-with-install-steps-for-windows                         → update-read…-for-windows
LUMA-1234-make-the-gauge-adapt-to-width                              → LUMA-1234-m…apt-to-width
2026-12-17-holiday-banner-and-promo-codes                            → 2026-12-17-…-promo-codes
wip-do-not-merge-experimental-cache-layer                            → wip-do-not-…-cache-layer
spike/evaluate-sqlite-vs-bolt-for-state-OPS-12                       → spike/evalu…state-OPS-12
Jane.Doe/try-a-new-separator-style-today                             → Jane.Doe/tr…-style-today
users/jdoe/2026/q4/infra-cost-review-FIN-778                         → users/jdoe/…view-FIN-778
feature/very/deeply/nested/path/for/no/reason                        → feature/ver…or/no/reason
hotfix-urgent-prod-down-INC-902341-rollback                          → …own-INC-902341-rollback
please-review-carefully-the-ENG-31337-change-to-the-billing-service  → …ENG-31337…lling-service
v2-rewrite-of-the-context-segment-and-gauge                          → v2-rewrite-…nt-and-gauge
ABC-1-ABC-2-ABC-3-combined-fixes-for-release                         → ABC-1-ABC-2…-for-release
JIRA-1234-JIRA-1235-two-tickets-one-branch-oops                      → JIRA-1234-J…-branch-oops
release-candidate-2026.12.17-final-final-v3                          → release-can…nal-final-v3
merge-upstream-main-into-our-long-running-fork                       → merge-upstr…running-fork
renderer-perf-improvements-part-3-of-5                               → renderer-pe…-part-3-of-5
worktree-bright-running-fox-refactor-renderer                        → worktree-br…tor-renderer
feature/PROJ-4821-add-oauth-login-flow                               → feature/PROJ-4821…n-flow
claude/project-thread-8jsza4                                         → claude/proj…hread-8jsza4
cursor/brand-click-id-param-9b1a                                     → cursor/bran…d-param-9b1a
dependabot/npm_and_yarn/typescript-eslint/parser-8.19.1              → dependabot/…arser-8.19.1
```

What the examples show:

- **Keys at the end** survive without help, since the middle cut keeps the
  tail.
- **Keys deep in the middle** stay whole, behind a leading `…`.
- **Several keys:** only the first is protected; later ones survive only
  if the cut spares them. Two tickets on one branch is rare.
- **Claude Code worktree branches** spend 9 columns on `worktree-`, a case
  for handling worktree branches specially; see the worktree question.

A first version of the rule, the end cut when a key was found and the
middle cut otherwise, was dropped: lowercase matching caught
`thread-8jsza4`, `param-9b1a` and `parser-8.19.1` as keys and then cut away
the parts that told branches apart, and a late key left the cut shorter
than its cap.

**Considered, not chosen:** shortening the prefix before cutting, as fish
shell abbreviates directories: `feature/LUMA-1234-make-the-gauge-adapt`
becomes `f/LUMA-1234…-gauge-adapt`. It keeps both the ticket and the tail,
at the cost of one more rule. A refinement if real names show the need.

**The key pattern.** From Atlassian's documentation, read 2026-12-17:

- A project key starts with a letter and holds letters, digits and
  underscores. Data Center's default is two or more uppercase letters,
  `[A-Z][A-Z]+`, changeable by an administrator; its maximum length is 10
  by default, configurable up to 255. Jira Cloud requires at least two
  characters, uppercase letters or numbers.
  ([Changing the project key format](https://confluence.atlassian.com/adminjiraserver/changing-the-project-key-format-938847081.html),
  [Configuring Jira application options](https://confluence.atlassian.com/adminjiraserver/configuring-jira-application-options-938847824.html),
  [Edit a project's details](https://support.atlassian.com/jira-cloud-administration/docs/edit-a-projects-details/))
- The issue key is the project key, a hyphen and a sequential number. No
  page read documents a limit on the number's digits.
- No Atlassian regex for finding keys in branch names was found.

So Luma HUD matches, ignoring case: a letter, then 1 to 9 letters, digits
or underscores, a hyphen, then 1 to 7 digits, followed by `-`, `/`, `_` or
the end of the name. The last condition rules out random suffixes and
versions such as `8jsza4`, `9b1a` and `8.19.1`:

```
(?i)(?:^|[^a-z0-9])([a-z][a-z0-9_]{1,9}-[0-9]{1,7})(?:[-/_]|$)
```

Go's regular expressions have no lookbehind, so the boundaries are matched
and the key taken from the capture group. The first key wins.

**False positives are mild.** Ignoring case still matches words such as
`part-3`, `node-20` or `utf-8` when a separator follows. The only effect is
that the middle cut shifts to keep them whole.

**Evidence: default branch names of agent tools and bots.** Gathered
2026-12-17 from documentation, source and a small sample of real pull
request branches on GitHub. The samples show format, not frequency.

| Source | Default pattern | Example | Distinguishing part |
|---|---|---|---|
| Claude Code `--worktree <name>` | `worktree-<name>` | `worktree-feature-auth`; unnamed `worktree-bright-running-fox` | After a shared prefix |
| Claude Code cloud sessions | `claude/<slug>-<6 random>`, observed | `claude/project-thread-8jsza4` | The end: siblings can share the whole slug |
| Claude GitHub Action | `claude/<type>-<number>-<YYYYMMDD-HHMM>`, cut at 50 | `claude/issue-123-20250101-1234` | Number in the middle, timestamp at the end |
| OpenAI Codex cloud | `codex/<description>`, observed | `codex/agent-web-search` | After the prefix |
| GitHub Copilot agent | `copilot/<description>`; formerly `copilot/fix-<uuid>` | `copilot/add-theme-switcher` | After the prefix; formerly the end |
| Cursor cloud agents | `cursor/<description>-<4 hex>` | `cursor/brand-click-id-param-9b1a` | Description, plus a suffix at the end |
| Devin | `devin/<timestamp>-<slug>`, observed | `devin/1797530913-proxy-restart-mode` | The slug: sibling timestamps share leading digits |
| Dependabot | `dependabot/<ecosystem>/<dependency>-<version>` | `dependabot/npm_and_yarn/lodash-4.17.21` | The end |
| Renovate | `renovate/<dependency>-<major>.x` | `renovate/eslint-4.x` | After the prefix, version at the end |
| Jira "Create branch" | `[<type>/]<KEY>-<summary>` | `feature/PROJ-123-add-login-page` | The key near the start; names can pass 100 characters |
| Conventional Branch | `<type>/<description>`, lowercase, ticket lowercased | `feature/issue-123-new-login` | After the prefix |

**What the evidence says:**

- **The shared part is almost always on the left**: `claude/`, `codex/`,
  `copilot/`, `cursor/`, `devin/`, `renovate/`, `dependabot/<ecosystem>/`,
  `worktree-`. Losing some of it costs little.
- **Four tools put the unique part at the very end**: Claude cloud sessions,
  Cursor, the Claude GitHub Action and the dependency bots. The end cut
  removes exactly what tells siblings apart.
- **Jira names are the exception**, with the key near the start and a long
  summary after it. The key rule covers them.

This supports the middle cut as the fallback. It stays a pick, to be
re-evaluated; the best remaining evidence is real branches from active
repositories, measured by how often two branches in one repository become
indistinguishable after each cut.

Could not confirm: the branch names of Claude Code's subagent and
background worktrees, Codex's documented format, and Devin's documented
format.

Sources:
[Claude Code worktrees](https://code.claude.com/docs/en/worktrees.md),
[claude-code-action branch template](https://raw.githubusercontent.com/anthropics/claude-code-action/main/src/utils/branch-template.ts),
[Copilot branch names](https://github.blog/changelog/2025-10-16-copilot-coding-agent-uses-better-branch-names-and-pull-request-titles),
[Cursor cloud agent API](https://cursor.com/docs/cloud-agent/api/endpoints.md),
[Dependabot options](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference),
[Renovate options](https://docs.renovatebot.com/configuration-options/),
[Conventional Branch](https://conventionalbranch.org/),
[Jira branch length](https://jira.atlassian.com/browse/JSWSERVER-16260),
[Codex branch naming](https://community.openai.com/t/branch-naming-is-there-any-way-to-set-it/1315157).

### Detached HEAD

When no branch is checked out:

```
… | 5h 37% | a1b2c3d          short commit
… | 5h 37% | v1.2.0           the tag, if one points here; otherwise the commit
… | 5h 37% | (detached)       just say so
```

Open. Suggested: the tag if one points here, otherwise the short commit.

### Outside a repository

The segment hides. No other option seemed sensible.

## Worktree with branch

Weighed on 2026-12-17. **Deferred until after the MVP release**, by the
maintainer's call; recorded here to come back to. Until then the branch
segment shows the branch as it is, which is option 1 below.

**What the harness gives.** When Claude Code makes a worktree, the harness
snapshot carries `worktree.name`, `worktree.branch` and
`worktree.original_branch`, the branch the session started from. Claude
Code names the branch `worktree-<name>` by default. For a Git worktree made
another way, `workspace.git_worktree` says the session is in one. See
*Evidence* under *Truncating long branch names*.

Each option is shown in three situations:

- **A**: a Claude Code worktree named `feature-auth`, on its default branch
  `worktree-feature-auth`.
- **B**: the same worktree, switched to `fix/login-timeout`.
- **C**: not in a worktree, on `main`.

`wt:` stands in for the mark in these examples; the mark itself is open,
below.

**1. Ignore worktrees: the branch only.** The MVP's behavior.

```
A  … | 5h 37% | worktree-feature-auth*
B  … | 5h 37% | fix/login-timeout*
C  … | 5h 37% | main*
```

Simplest. Spends 9 columns on `worktree-`, and in B nothing says the
session is in a worktree.

**2. A mark in a worktree, the branch as it is.**

```
A  … | 5h 37% | wt:worktree-feature-auth*
B  … | 5h 37% | wt:fix/login-timeout*
C  … | 5h 37% | main*
```

Always says "worktree". Still redundant in A, with more columns of
overhead.

**3. A mark, and the default prefix stripped.**

```
A  … | 5h 37% | wt:feature-auth*
B  … | 5h 37% | wt:fix/login-timeout*
C  … | 5h 37% | main*
```

When the branch is exactly `worktree-<name>`, show only the name: the mark
already says "worktree". Otherwise show the branch. Compact, and nothing is
lost. The suggestion when this was weighed.

**4. The worktree name and the branch, both, when they differ.**

```
A  … | 5h 37% | wt:feature-auth*
B  … | 5h 37% | wt:feature-auth@fix/login-timeout*
C  … | 5h 37% | main*
```

The most informative: B says which worktree as well as which branch. The
longest, so the branch cap bites more often.

**5. Where it came from.**

```
A  … | 5h 37% | wt:feature-auth* ←main
```

Adds `original_branch`. Useful, but rarely what a glance needs: a candidate
for `full.git` rather than `slim.core`.

### The worktree mark

Open. The maintainer likes `@` best so far, is not keen on `wt:`, and
wonders about a single-character mark, the way `*` marks uncommitted
changes. A mark could sit before the name, as a prefix, or after it, as a
suffix beside `*`.

| Mark | Example | Width | Note |
|---|---|---|---|
| `@` prefix | `@feature-auth*` | 1, ASCII | The favorite so far. Reads as "at", fitting "at this worktree"; also reads as an email or a mention. |
| `wt:` prefix | `wt:feature-auth*` | 3, ASCII | Plain and readable, but not liked, and the widest. |
| `+` suffix | `feature-auth*+` | 1, ASCII | Pairs with `*` as a state mark. `+` often means "added". |
| `^` suffix | `feature-auth*^` | 1, ASCII | Pairs with `*`. Reads as "up" or "parent". |
| `~` prefix | `~feature-auth*` | 1, ASCII | Short, but reads as the home directory. |
| `⎇` prefix | `⎇ feature-auth*` | 1 or 2 | The conventional branch symbol in powerline-style prompts. Ambiguous width; missing from some fonts. |
| `⑂` prefix | `⑂feature-auth*` | 1 or 2 | Looks like a fork. Poor font coverage. |
| `⋔` prefix | `⋔feature-auth*` | 1 | "Pitchfork", reads as a fork. In most math-capable fonts. |
| `↳` prefix | `↳feature-auth*` | 1 | "Branched off from". Common in fonts. |
| `◇` prefix | `◇feature-auth*` | 1 or 2 | A neutral marker. Ambiguous width. |
| Nerd Font icon | a worktree or tree glyph | 1 or 2 | Needs a patched font; emoji-style icons were rejected in prior-art.md. |
| No mark: color or emphasis | `feature-auth*` styled | 0 | Invisible under `NO_COLOR`, and breaks "color means a threshold". |

Glyphs outside ASCII share the gauge's ambiguous-width risk
([research-gauge.md](../../research-gauge.md)), and fall back to an ASCII
mark under the plain-text charset. `@` may also be "too long" in one sense:
it lengthens every worktree branch by a column that the 30-column cap then
takes from the name.

**To decide after the MVP:** which option, which mark, and whether the
mark is a prefix or a suffix beside `*`.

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

## The five-hour window: pace

### The goal

Agreed with the maintainer on 2026-12-17. This is the vision; the numbers
below serve it and may change without changing it.

**Color says whether you will make it to the reset, not how much you have
used.** A high number is fine if you are on course to last; a low number is
a problem if you are burning too fast.

- **Plain**: you will make it. Under pace, on pace, or near the end with
  nothing left to run out in.
- **Yellow**: you might still make it, but it is questionable. Yellow helps
  you stay on track: a nudge to watch your pace, while there is still room
  to correct gently. It comes first, so a steady climb never jumps straight
  to red, and it stays while you are recovering.
- **Red**: you will not make it unless you change something. Red says you
  must change your behavior now: slow down, switch to a cheaper model,
  hand work off, or stop.

How it should feel:

- **Bursts do not count.** One big request or a fan-out of subagents does
  not color the line; only a trend does.
- **Yellow means something.** It neither shows most of the time nor flashes
  just before red; there is time to act on it.
- **Sensitivity follows the value of a warning.** Loose at the start, when
  a few points swing the reading and it cannot be trusted yet; tightest
  when the reading is trustworthy and there is still plenty of time to act;
  loose again near the end, when there is little time left to run out in.
- **Recovery shows.** Slowing down is visible, red easing to yellow and
  then to plain.

### Deriving the numbers

A warning is worth most when the pace reading can be trusted and there is
time left to act. Trust grows as the window goes on and early bursts
average out, settling over a time τ; time to act falls to nothing at the
reset. Their product, trust × time left, peaks early:

| Reading settles in about | Peak at | Within 85% of peak |
|---|---|---|
| 25 minutes (τ 8%) | 19% elapsed | 9% to 37% |
| 30 minutes (τ 10%) | 22% | 11% to 40% |
| 45 minutes (τ 15%) | 27% | 14% to 46% |
| 1 hour (τ 20%) | 30% | 16% to 50% |

So the tolerance is tightest from about 15% to 45% elapsed, and can be
derived from the curve: tightest at its peak, looser in proportion where a
warning is worth less. That leaves two numbers to tune with real usage: τ,
and the tightest tolerance. The maintainer's first guess was 20% to 50%.

### v0.1: stateless pace

Decided 2026-12-17: v0.1 ships without memory between updates, so it can
only compare used against time elapsed. Memory, and the full model below,
come in v0.5.

- **Yellow** when used is over elapsed by more than the tolerance: the
  U-shaped curve, loose at the start, tight from about 20% to 50% elapsed,
  loose near the end.
- **Red** when over by 5 more points than that, the red line not loosening
  near the end. Red also at 100% used.

```
0.8x steady              plain throughout
0.8x + small bursts      plain throughout
0.8x + 1 big burst       yellow at 101, plain at 108
early burst, then 0.8x   plain throughout
0.99x, ends at 99%       plain throughout
1.0x steady              red at 300                      (out exactly at the reset)
1.1x steady              yellow at 90, red at 273        (runs out at 273)
1.2x steady              yellow at 57, red at 121        (runs out at 250)
speeds up 0.6x→1.6x      yellow at 235, red at 251       (runs out at 263)
hot start, slows         yellow at 33, red at 38, yellow at 195, plain at 223
late surge 0.7x→2x       red at 293                      (runs out at 293)
2x steady                yellow at 29, red at 31         (runs out at 150)
```

Checked by the tests in `internal/collect`, which use exact arithmetic.
The first simulation used floating point, which moved two events by a
minute: the return to yellow after a hot start (195, not 196), and 1.0x,
which reaches exactly 100% at the reset and so shows red for that last
minute.

**What it meets of the goal:** bursts, on pace and the near end stay
plain; recovery shows, since the gap between used and elapsed shrinks when
usage slows.

**Known weaknesses, for v0.5's memory to fix:** a fast burn shows yellow
for only a couple of minutes before red; a slow overrun stays yellow until
it runs out, with no red; speeding up from under pace is warned late.

### How the model was found

Weighed 2026-12-17. The maintainer's meanings: color is about pace, not
level.

- **Under, and on course to stay under**: plain.
- **Over, and on course to stay over**: red.
- **Over, but on course to make it**: yellow.
- Yellow should not appear so early, or so briefly before red, that it
  means nothing; and going straight to red would annoy.

Here *over* means more of the window used than time elapsed, and *on
course* means where the current rate leads by the reset.

**A first formula, dropped.** Yellow within 10 points of pace, red over
pace, from 10% used. Simulated across the window, an early burst that
settles was red for 40 minutes, 0.8x pace was yellow for an hour, and
exact pace was red throughout.

```
                          5    10    15    20    30    45    60    90   120   180   240   minutes
0.8x pace                 .     .     .     .     .   yel   yel   yel   yel     .     .
1.0x pace                 .     .     .     .   RED   RED   RED   RED   RED   RED   RED
burst then 0.8x           .     .     .   RED   RED   RED   RED   yel   yel   yel     .
burst then 1.2x           .     .   RED   RED   RED   RED   RED   RED   RED   RED   RED
2.5x pace                 .     .   RED   RED   RED   RED   RED   RED   RED   RED   RED
```

**A second formula, average pace.** Projected use at reset = used ÷
max(elapsed, 20%); yellow at 95% projected, red at 110%, red at 90% used
regardless. The 20% minimum treats the first hour as at least an hour, so
one early burst colors nothing.

```
                          5    10    15    20    30    45    60    90   120   180   240   280
0.8x pace                 .     .     .     .     .     .     .     .     .     .     .     .
1.0x pace                 .     .     .     .     .     .   yel   yel   yel   yel   yel   RED
1.2x pace                 .     .     .     .     .     .   RED   RED   RED   RED   RED   RED
burst then 0.8x           .     .     .     .     .     .   yel   yel     .     .     .     .
burst then 1.2x           .     .     .     .     .   RED   RED   RED   RED   RED   RED   RED
1.5x pace                 .     .     .     .     .   RED   RED   RED   RED   RED   RED   RED
2.5x pace                 .     .     .     .   RED   RED   RED   RED   RED   RED   RED   RED
```

Better, but 1.2x goes straight to red, and it cannot tell "over but
slowing" from "over and staying over": average pace knows only the
position, not the direction.

**Position and direction.** The maintainer's meanings need both: where
usage is against time, and where the *recent* rate leads.

| | On course to stay under | On course to go over |
|---|---|---|
| **Under pace now** | plain | yellow: accelerating; warns before red |
| **Over pace now** | yellow: slowing, recovering | red |

This gives yellow before red when usage accelerates, and yellow after red
when it slows, so red is never the first warning for a steady climb. The
cost: the recent rate needs earlier samples, which the harness snapshot
does not carry. Luma HUD would keep a few samples of the window's used
percentage with their times, a small cache keyed by the window's reset
time and shared by every session, since usage windows are per account.
That is new state, to weigh against R12 and ADR-0002.

**Smoothing, so small bursts do not hurt.** The maintainer's requirement:
one big request or a subagent fan-out should not color the line. Three
smoothing measures, simulated together:

- **A smoothed recent rate**: an exponential moving average of the burn
  rate with a 20-minute half-life, so a burst spreads out instead of
  spiking.
- **Blended with the window's average rate**, three quarters recent and one
  quarter average, the average taken over at least the first hour. The
  average damps bursts; the recent rate sees speeding up and slowing down.
- **A 5-point tolerance** both ways: over pace means more than 5 points
  over; on course to go over means projected past 105%. Exact pace stays
  plain. No color in the first 20 minutes; red at 100% used.

```
                           10   20   30   45   60   90  120  150  180  210  240  270  299   minutes
0.8x steady                 .    .    .    .    .    .    .    .    .    .    .    .    .
0.8x + small bursts         .    .    .    .    .    .    .    .    .    .    .    .    .
0.8x + 1 big burst          .    .    .    .    .    .  yel    .    .    .    .    .    .
early burst, then 0.8x      .  yel    .    .    .    .    .    .    .    .    .    .    .
1.0x steady                 .    .    .    .    .    .    .    .    .    .    .    .    .
speeds up 0.6x→1.6x         .    .    .    .    .    .    .    .  yel  yel  RED  RED  RED
1.2x steady                 .    .    .  yel  yel  RED  RED  RED  RED  RED  RED  RED  RED
hot start, slows            .  RED  RED  RED  RED  RED  RED  RED  yel  yel    .    .    .
2x steady                   .  RED  RED  RED  RED  RED  RED  RED  RED  RED  RED  RED  RED
```

- **Bursts:** small ones never color; a 12-point burst gives a brief
  yellow; an early burst, one flash.
- **Speeding up** gets about an hour of yellow before red.
- **Slowing after a hot start** goes red, then yellow about an hour after
  slowing, then plain.
- **On pace or under** stays plain.

Two blends were tried first. Recent rate alone (30-minute half-life)
flickered on exact pace and gave yellow for 25 minutes after an early
burst. Half recent and half average smoothed bursts fully but held red for
about 90 minutes after slowing. Three quarters recent is the balance.

This blend was superseded by the model below.

**The maintainer's refinements:**

- **Near the end, nothing to warn about.** At 99% used with one minute to
  go, the line is plain: there is no time left to run out in.
- **Yellow means over pace**, such as more than 20% used at 20% of the
  window.
- **Red means staying wrong too long**: over pace, and not slowing, for a
  sustained time, not on the first sign.
- **Sensitivity follows the window.** Loose at the start, where a few
  points swing the ratio; tightest from 20% to 50% elapsed; loose again
  toward the end.

**The current model:**

- **Tolerance, U-shaped:** 15 points over pace at the start, falling to 3
  by 20% elapsed, 3 until 50%, rising to 10 by the reset.
- **Yellow** after 10 minutes either over pace past the tolerance, or
  heading over: at the smoothed recent rate (20-minute half-life), running
  out more than 20 minutes before the reset, from 20% elapsed.
- **Red** after 30 minutes over pace past the tolerance while not slowing
  down, or at 100% used.
- **Back to yellow** when the smoothed rate falls below pace; **plain** when
  usage is back within the tolerance.

```
0.8x steady              plain throughout
0.8x + small bursts      plain throughout
0.8x + 1 big burst       yellow at 110, plain at 136
early burst, then 0.8x   plain throughout
0.99x, ends at 99%       plain throughout
1.0x steady              plain throughout
1.1x steady              yellow at 69, red at 119      (runs out at 273)
1.2x steady              yellow at 66, red at 86       (runs out at 250)
speeds up 0.6x→1.6x      yellow at 171, red at 263     (runs out at 263)
hot start, slows         yellow at 42, red at 62, yellow at 125, plain at 223
late surge 0.7x→2x       red at 293                    (runs out at 293)
2x steady                yellow at 38, red at 58       (runs out at 150)
```

Minutes into a 300-minute window. What it does:

- **Under pace, on pace, bursts and the near end stay plain.** A 12-point
  burst gives 26 minutes of yellow.
- **Every run-out but one is warned well ahead**: 1.1x gets 3 hours of
  yellow and red, 2x gets yellow at 38 minutes.
- **Recovery shows**: a hot start that slows goes red, then yellow, then
  plain.
- **A late surge is not warned**: it runs out 7 minutes before the reset,
  which by the near-end rule matters little.
- **Speeding up from under pace** gets 90 minutes of yellow but red only
  when it runs out, since it never sits far over pace. A rule for red when
  heading over for too long would catch it; not yet tried.

**Proposed, to tune with phase 2's logs:** the tolerance curve 15, 3, 3,
10; yellow after 10 minutes; red after 30; a 20-minute half-life; heading
over means 20 minutes early. The usage is synthetic; real usage will
decide.

## Open questions

See the open questions in [mockup.md](mockup.md).

## Dead ends

None yet.
