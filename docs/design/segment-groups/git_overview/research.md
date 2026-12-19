# `group.git_overview` research

What was weighed for this segment group: evidence and options, not the
design, which goes in its `design.md` (ADR-0020).

## Candidate marks

**Recorded by the maintainer on 2026-12-18** as options for this group: the
marks common in shell prompts, each a possible segment, off by default
unless its design decides otherwise. Which to offer, and in what form, is
decided in the design (proposal, P15). Each needs checking against R4: no
special font, so glyphs such as `⇡` may need a plain form.

| Mark | Means | Seen in |
|---|---|---|
| `*` | Any uncommitted change | Git's own prompt script, VS Code |
| `+123 -234` | Lines added and removed | Many prompts |
| `+` / `!` / `?` | Staged / modified / untracked | Starship |
| `+2 ~3 -1` | Files added / modified / deleted | posh-git |
| `$` | Stashes | Starship |
| `=` | Conflicts | Starship |
| `⇡2 ⇣1` | Commits ahead / behind upstream | Starship, Powerlevel10k |

Notes from the catalog review, 2026-12-18:

- **Ahead and behind** are only as fresh as the last fetch, and Luma HUD
  never fetches (R10). "Ahead" counts the person's own commits, so it is
  always accurate; "behind" may be stale.
- **Style classes `added` and `removed`,** named by the maintainer on
  2026-12-18, for marks such as `+123 -234`; first said as add and
  subtract. Both are classes now: `added` green, as GitHub shows it, and
  `removed` the `critical` color. Which marks use them is for this segment
  group's design. Weigh against R5: color is sparing.
- **`*` already prompts the decision** that there are changes; the counts
  and line totals add size, which matters before a commit, a new task or a
  handover.

## What popular prompts show

Recalled on 2026-12-18, from memory, not checked against each tool's docs;
the exact symbols may be slightly off.

| Tool | Default look | Notes |
|---|---|---|
| Git's own prompt script, `git-prompt.sh` | `(main)` | Branch only; every mark off unless turned on |
| VS Code, status bar | `main*` `↓1↑2` | `*` for any change, plus a sync count |
| Oh My Zsh, its default theme | `git:(main) ✗` | `✗` for any change |
| Starship | `main [!?⇡1]` | Several marks in brackets |
| Powerlevel10k | `main ⇣1⇡2 *1 ~2 +3 !4 ?5` | Counts beside each mark |
| posh-git | `[main ≡ +1 ~2 -0 \| ~1 !]` | Staged and unstaged counts apart |

| Mark | Git's script, when on | Starship | Powerlevel10k | posh-git |
|---|---|---|---|---|
| Staged | `+` | `+` | `+3` | `+1 ~2 -0` before the bar |
| Unstaged | `*` | `!` | `!4` | after the bar, then `!` |
| Untracked | `%` | `?` | `?5` | with unstaged |
| Stashes | `$` | `$` | `*1` | |
| Conflicts | | `=` | `~2` | |
| Ahead, behind | `>`, `<`, `=` when even | `⇡`, `⇣` | `⇡`, `⇣` | `↑`, `↓`, `≡` when even |
| Lines added, removed | | `+123 -45`, off by default | | |

The same symbol means different things across tools: `=` is conflicts in
Starship and even with upstream in Git's script; `*` is unstaged in Git's
script and stashes in Powerlevel10k; `~` is conflicts in Powerlevel10k and
modified in posh-git. The plainest tools show one mark for any change, as
VS Code's `*`, which v0.2 follows.

## An icon, and ahead and behind

Drawn on 2026-12-18 for the maintainer. `⎇` is the branch symbol in most
fonts; a Nerd Font glyph is left out, since it needs a special font (R4).

Ahead and behind with `⇣⇡`:

```
no icon             Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | main* ⇣1⇡2
icon, with space    Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | ⎇ main* ⇣1⇡2
icon, no space      Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | ⎇main* ⇣1⇡2
text label          Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | git:main* ⇣1⇡2
```

The same with `↓↑`, which more fonts have:

```
no icon             Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | main* ↓1↑2
icon, with space    Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | ⎇ main* ↓1↑2
icon, no space      Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | ⎇main* ↓1↑2
```

| Piece | Risk | Notes |
|---|---|---|
| `↓1↑2` | Low | In almost every font |
| `⇣1⇡2` | Medium | Missing from some fonts, which draw a box; needs a terminal check, as the gauge's glyphs had |
| `⎇` | Medium | The same font question; some terminals draw it wider than one column, which upsets the line's width |
| `git:` | None | Plain text; four columns more |

**Coloring behind and ahead, agreed with the maintainer on 2026-12-18:**
plain by default; a person may color each, from a threshold of commits,
by urgency, `warn`, or by direction, `removed` for behind and `added` for
ahead, chosen with `color_as`:

```
git.commits_behind.color_when  = []         # default: never colored
git.commits_behind.color_as    = "warn"     # or "removed": red, like a diff
git.commits_behind.threshold   = 1          # colored from this many commits

git.commits_ahead.color_when   = []
git.commits_ahead.color_as     = "warn"     # or "added": green
git.commits_ahead.threshold    = 1
```

Urgency is the more useful to the maintainer, so `warn` is the default
class. The threshold, changed the same day: colored when the count goes
over it, not from it; defaults 0 behind, any commit, and 5 ahead, with 10
weighed, so ordinary work stays plain. No other candidate mark joins the MVP: `+123 -234`, `+ ! ?`, `+2 ~3 -1`, `$` and `=` are options after it, off by default, agreed with the maintainer the same day. The branch is on by default, not required, so a person can turn it off; a branch shown only when relevant is for after the MVP. The icon became `git.label`, named by the maintainer: a Nerd Font glyph first, `nf-dev-git_branch`, then `⎇`, then `git:`; since Luma HUD cannot tell the font, the agent sets `git.label.style` when it turns the label on (G12). Weighed: the Nerd Font glyph by default, a box for anyone without one; `⎇` by default. The branch keeps a cap of 50 columns, configurable as `git.branch.max_length`, named by the maintainer; v0.3's `branch.cap`. Weighed: dropping it now that a long group falls to the next line; `limit`, `max_width`. Split the same day into an indicator and a count each, `git.commits_behind_indicator` and `git.commits_behind`, `git.commits_ahead_indicator` and `git.commits_ahead`, so a person chooses to color the indicator, the count or both; the indicator alone by default. Named *indicator* by the maintainer, over *arrow*, wrong if `▾▴` replace `⇣⇡`, *mark*, and *icon*, taken by `git.label`. Colored by default after all, the same day: behind and ahead take `color_when = ["warn"]`, amber past their thresholds; the rest of Git stays plain. Weighed: direction alone, red and green like a diff, which puts the
critical color on something not urgent; a threshold only; `color_as`
without `color_when`; the names `commits_behind_threshold`, folded under
the segment's own name.

**The order, 2026-12-18:** the counts stay after the branch, `main* ⇣1⇡2`, kept by the maintainer: it reads as the branch and then its state, as Git and most prompts read, and shrinking never cuts the counts (SGR20). Weighed: the counts first, `⇣1⇡2 main*`, which keeps them in one place however long the branch.

**Agreed for the MVP, 2026-12-18:** `main* ⇣1⇡2` is the default: behind, then ahead, no space between. `git.label` is in the MVP, before the branch, off by default. Git's branch, mark and icon take no color by default; behind and ahead do, past their thresholds. `git.dirty` keeps its name, since it covers `?` too, which *uncommitted* would not.

**The maintainer's view, 2026-12-18:** `main* ⇣1⇡2` looks best, and reads
a little more easily than `main* ↓1↑2`. Without an icon, `main` alone can
leave a person wondering what it is; but no icon by default may be better.
Not yet settled.

**Other arrows weighed, 2026-12-18:**

```
dashed arrows        main* ⇣1⇡2
plain arrows         main* ↓1↑2
small triangles      main* ▾1▴2
triangles            main* ▼1▲2
double arrows        main* ⇓1⇑2
arrows to a bar      main* ↧1↥2
chevrons             main* ˅1˄2
logic signs          main* ∨1∧2
ASCII                main* v1^2
ASCII, Git's script  main* <1>2
```

| Option | Readability | Font risk |
|---|---|---|
| `⇣⇡`, dashed | Good | Medium: missing from some fonts |
| `↓↑`, plain | Good | Low: almost every font |
| `▾▴`, small triangles | Good: compact, beside numbers | Low: the same block of shapes as the gauge's `▓░` |
| `▼▲`, triangles | Strong, a bit heavy | Low, though some terminals draw them wider |
| `⇓⇑`, double | Heavy | Medium |
| `↧↥`, to a bar | Fussy at small sizes | Medium |
| `˅˄`, `∨∧` | Thin; read as letters | Low |
| `v^`, `<>` | `v` reads as a letter, `<>` as less and more | None |

`⬇⬆` were left out: some terminals draw them as colored emoji (R4).

**The maintainer's order, 2026-12-18:** dashed arrows first, `⇣⇡`; small
triangles second, `▾▴`. Pending a check in real terminals, as the gauge's
glyphs had; if `⇣⇡` draws a box or the wrong width anywhere common, `▾▴`.

**What the glyphs are, checked on 2026-12-18:**

| Glyph | Code point | Unicode width | In monospace fonts |
|---|---|---|---|
| `⇣` `⇡` | U+21E3, U+21E1, dashed arrows | Narrow: one column | In Menlo, macOS's default monospace font; not in several other common monospace fonts checked |
| `▾` `▴` | U+25BE, U+25B4, small triangles | Narrow: one column | In more monospace fonts than the arrows |
| `⎇` | U+2387, alternative key symbol | Narrow: one column | In none of the common monospace fonts checked; a terminal draws it from a fallback font, which may set it wider |
| `nf-dev-git_branch` | U+E725, private use | Ambiguous: one or two | Only in Nerd Fonts |

So `⇣⇡` should draw at one column in most terminals, but a font without
them draws a box or borrows a fallback; the check in real terminals
stands before the release. `⎇` is the riskiest; it is only
`git.label.style = "symbol"`, and the label is off by default, so it
never reaches the default line. When the agent turns the label on without
a Nerd Font, `text`, `git:`, is the safe choice. Unicode width from the
Unicode Character Database's East Asian Width.

The sections below were moved here on 2026-12-18 from the research of
the first design, before the pivot, when the branch was one segment with
parts.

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

**Agreed with the maintainer on 2026-12-18, replacing the middle cut below:
the key, then the end, then the start; with no key, the end.** Found in
testing v0.4: the middle cut, keeping the start, kept less of the end with
more room, `…LUMA-1234…rminals*` in 19 columns but `feature/LUMA-1234…s*`
in 20, and the end is what tells parallel agents' branches apart, while a
start such as `feature/` is the same on many. The analysis below stays as
it was weighed.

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

## Ideas for later

- **Showing zero behind and ahead,** such as `main ⇣0⇡0`, as a choice: hidden
  at zero by default, agreed with the maintainer on 2026-12-18. A setting
  to show them is for after the MVP, if asked for.
- **Coloring the branch,** raised by the maintainer on 2026-12-18, before
  or after the MVP: some people will want `git.branch` colored, with its
  own `color_when` and a condition for when. Three kinds weighed so far:

  | When | Condition | Class | Notes |
  |---|---|---|---|
  | The tree is not clean | Uncommitted changes, or commits to push or pull | `warn` | Repeats what `*` and the indicators say, on a larger thing; principle 3 prefers the smaller |
  | Not on the main branch | The branch is not `main`, or the repository's default | `warn`, or a class of its own | Useful where working on `main` is a mistake, or the reverse |
  | Always | None | `normal`, perhaps blue, a class planned for after the MVP | A look many prompts have: Git always blue; a display choice, weighed against principle 10 and R5 |

  Each fits `color_when` as it stands, apart from always, which needs the
  `normal` class.

## Names weighed

**Ahead and behind,** 2026-12-18: two segments, not one, since each shows
only above zero and they mostly come apart; ahead is always fresh, behind
only as of the last fetch; and they ask different actions, push and pull.
Named `git.commits_behind` and `git.commits_ahead` by the maintainer,
which keep Git's own words, "ahead of 'origin/main' by 2 commits". Also
weighed: `git.ahead_behind`, two things in one name; `git.upstream`,
`git.sync`, `git.divergence`, `git.unpushed` and `git.unpulled`,
`git.to_push` and `git.to_pull`, `git.outgoing` and `git.incoming`,
`git.ahead_of_upstream`, `git.local_commits` and `git.remote_commits`.


Named `group.git_overview` by the maintainer on 2026-12-18: it holds more
than the branch. First `git.branch`, before segment groups were named
`group.group_name` (P38). Also weighed: `git_status`, close but the group
is more than `git status` reports, and "status" collides with the status
line; `git_state`, `git_work`, `git_tree`, `git_summary`; `git_bearings`,
exact but a metaphor; `git_core`, which collides with the catalog's
*Core*; `git`, wrong once Git has a second segment group.

## Dead ends

None yet.
