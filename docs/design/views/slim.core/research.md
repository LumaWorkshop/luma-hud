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

Every rating is Undetermined: the catalog research has not been done yet.

| Catalog row | Slim | Full | In this view | Why |
|---|---|---|---|---|
| Model and version | Undetermined | Undetermined | Yes | Which model is working |
| Reasoning effort | Undetermined | Undetermined | Yes | How hard it is thinking |
| Context percentage | Undetermined | Undetermined | Yes | How close to compaction |
| 5-hour usage | Undetermined | Undetermined | Yes | How much of the short window is used |
| 7-day usage | Undetermined | Undetermined | Candidate | Only worth showing when off pace |
| Git branch | Undetermined | Undetermined | Candidate | Wanted, last on the line; needs Git, phase 3, or `worktree.branch` in a harness worktree |
| Worktree | Undetermined | Undetermined | Candidate | With branch, when a worktree is in play; how they share a segment is to research |
| Worktree branch | Undetermined | Undetermined | Candidate | The branch inside a harness worktree, native |
| Estimated API cost | Undetermined | Undetermined | Yes | In the five-hour window's place on API-key accounts only |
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
uncommitted changes; long names cut to 24 columns by default, the cap a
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
… | 5h 37% | feature/LUMA-1234-make…                    keep the start, cap ~24
… | 5h 37% | feature/…-the-gauge-adapt                  cut the middle
… | 5h 37% | LUMA-1234-make-the-gauge-adapt             drop the prefix before the last /
```

Cut at 24 columns by default; the cap is configurable. Since branch is
last, even no cap only pushes branch itself off the edge, but a cap keeps
the line predictable. Which part to keep is the next section.

### Truncating long branch names

Analysed on 2026-12-17. The question: when a branch name is longer than
its cap, which part is most useful to keep?

**Where the distinguishing part sits.** Each style fails a different cut,
at 24 columns:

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

**The rule, chosen by the maintainer:**

1. **A Jira-style key wins.** If the name holds a key such as `WORK-1234`
   or `work-1234`, the key is always shown, and the cut is made around it:
   the end is cut if the key fits from the start; otherwise what comes
   before the key is dropped. Upper or lower case: people often lowercase
   branch names. The pattern is under *The key pattern* below.
2. **Otherwise, cut the middle.** Picked for now, to be re-evaluated: it
   keeps agent suffixes and bot package names, which the end cut loses.

```
feature/LUMA-1234-make-the-gauge-adapt             → feature/LUMA-1234-make-…
users/jdoe/hotfix/WORK-56-fix-render-deadline      → …WORK-56-fix-render-dea…
release/2026-12/PROJ-123456-ship-it-now-please     → …PROJ-123456-ship-it-no…
jdoe/gauge-adapt-for-narrow-terminals              → jdoe/gauge-…ow-terminals
claude/fix-render-deadline-a1b2c3                  → claude/fix-…dline-a1b2c3
dependabot/npm_and_yarn/lodash-4.17.21             → dependabot/…dash-4.17.21
feature/luma-1234-lowercase-key-now-found          → feature/luma-1234-lower…
users/jdoe/hotfix/work-56-fix-render-deadline      → …work-56-fix-render-dea…
```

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
or underscores, a hyphen, then 1 to 7 digits, standing alone:

```
(?i)(?:^|[^a-z0-9])([a-z][a-z0-9_]{1,9}-[0-9]{1,7})(?:[^0-9]|$)
```

Go's regular expressions have no lookbehind, so the boundaries are matched
and the key taken from the capture group. The first key wins.

**False positives are harmless.** Ignoring case also matches `fix-42` and
`node-18`. The only effect is that those characters stay visible, which is
rarely worse than the middle cut:

```
fix-42-typo-in-the-long-readme-file       → fix-42-typo-in-the-long…
chore/node-18-upgrade-for-the-whole-repo  → chore/node-18-upgrade-f…
```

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

## Open questions

See the open questions in [mockup-v1.md](mockup-v1.md).

## Dead ends

None yet.
