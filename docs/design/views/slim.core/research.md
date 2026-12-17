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
3. **The cap is 30 columns by default for now**, and configurable. 30 is
   the largest that fits R2's 76 in `slim.core`'s longest state: 40
   columns, the separator, 30 for branch and 1 for `*`. It is a starting
   point, not settled: the default may change once branch is used for real,
   or when other segments join `slim.core` and take some of the room.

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
middle cut otherwise, was dropped the same day: lowercase matching caught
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

**To research:**

- Evidence on how model quality changes with context length, for current
  models: at what share of the window, or what absolute token count,
  reliability measurably drops. Published long-context evaluations are the
  place to start.
- What a typical baseline is, and what counts as bloated.
- Whether thresholds should be absolute tokens rather than a percentage,
  since a 1M window and a 200k one differ.

## Open questions

See the open questions in [mockup-v1.md](mockup-v1.md).

## Dead ends

None yet.
