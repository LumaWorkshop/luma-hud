# The agent interface: plan

How v0.5 is built: what ships, in what order, how each piece is checked,
and the choices the plan still needs. Step 6 of [work.md](work.md). What
the agent must do is in [purpose.md](purpose.md), how it works in
[design.md](design.md), what was agreed in [research.md](research.md).

**First draft, 2026-12-19, for review.** Nothing is built until the
maintainer approves the plan. Every open choice is in *Choices*, with a
lean.

## What v0.5 ships

| Piece | What a person gets | Requirements |
|---|---|---|
| One-session changes | `set` and `unset --session <id>`: a change for one session, kept through resume, the latest change winning | AR4, ADR-0021 |
| `print` | The composite drawn here, once, as `render` drew it: `--last`, `--session`, `--with`, `--without`, `--columns`, `--given`, `--labels`, `--why` | AR3, AR9, AR11, AR32, R45 |
| `segments` | Every segment, by facet: whether it is on, how it looks, what it shows; `--filter facet=`; a flag for every setting | AR12, AR13 |
| The skill `hud` | `skills/hud/`: `SKILL.md`, `style.md`, `examples.md`, `vocabulary.md`; installed by `hud install`; a plugin wrapper beside it | AR1 to AR38, but views and noticing |
| The pipeline, step 7 | `scripts/check` warns when a design is ahead of its code; a recipe agents follow; each segment's plain words in the code | research-knowledge.md |

**Not in v0.5:** views and presets (v0.6), stubbed in the skill; noticing
(AR26); `hud undo`; coloring the branch; a `/hud` shortcut.

## Build order

Each slice lands on `main` on its own, after `scripts/check`, so the live
status line never sees half a feature. A slice that touches `render` is
measured against R7 before it lands.

| # | Slice | What is built | How it is checked |
|---|---|---|---|
| 0 | **Spikes** | Nothing in the code. The questions the build depends on, tried in a scratch setup, answers recorded in research.md, *Findings*: see *Spikes* | Each answered yes or no, with what was seen |
| 1 | **The pipeline** (step 7) | Designed with the maintainer first. Then: the check in `scripts/check`; the recipe in a document; each segment gets its plain words in the code: a short name, for labels, and what it shows, for `segments` and `--why` | The check warns on a design marked ahead of its code, and is quiet today; a test that every segment has both |
| 2 | **One-session changes** (6a) | `--session` on `set` and `unset`; a file per session; when each change was made, everywhere and per session; `render` layering a session's changes over `config.toml`, the latest winning; `session.keep_for`, and removing what is older | Go tests: set for a session, then everywhere, and the session's loses; resume keeps it; a stale one is removed; another session is untouched |
| 3 | **The last update** (6b) | `render` keeping each session's latest input and width | R7 measured before and after; the file is small and written only when it changes |
| 4 | **`print`** (6c) | `--last`, `--session`, `--with`, `--without`, `--columns`; names the session it drew and the line count. It reuses `render`'s code, never a copy | Go tests: `print --session` draws what `render` drew; `--with` changes nothing on disk (R45). The release check adds `print --last` after `render`, expecting the same line |
| 5 | **What the agent reads** | `print --given`, `--labels` (the anatomy, D2's layout), `--why`; `segments` with `--filter facet=` and the settings flag | Go tests: the anatomy's carets sit under each piece, one, two and three lines; `--given git.branch=…` cuts as git_overview's design says; `--why` names the condition behind each color |
| 6 | **The skill** | The four files, from design.md and the agreed answers; `vocabulary.md` by generate, assemble, review; views and presets as stubs | A test that every glossary term has a vocabulary row and every row a term; the maintainer reads each file |
| 7 | **Installing it** | The skill built into the program; `install` writes it, `--no-skill`, `--project` and `--local`; `uninstall` removes only its own; `doctor` warns on a mismatch; `.claude-plugin/` at the root | Go tests in a throwaway home: install, upgrade, uninstall, mismatch |
| 8 | **The skill tried** | The design's scenarios run against Claude Code with the skill installed, in a throwaway home; then the maintainer uses it | Each scenario's transcript and `config.toml` checked; see *Choices*, 9 |
| 9 | **Release v0.5.0** | README, `setup.md`, the roadmap, the release plan, ADR-0021, the requirements; the release check | Asked for before tagging, as every release |

The order puts the risky unknowns first (0), then what everything else
reads (1, 2), then the commands, so the skill is written against
commands that exist.

## Spikes

What the build leans on and no one has seen yet. Tried first; a "no"
changes the plan before code depends on it.

| # | Question | If no |
|---|---|---|
| S1 | Claude Code fills in `${CLAUDE_SESSION_ID}` in a personal skill's text, and it is the same id `render` receives | ADR-0021's revisit trigger: the skill cannot pass its session; back to the maintainer |
| S2 | `/clear` starts a new session id | One-session changes outlive `/clear`; say so in the skill |
| S3 | Color shows in what the agent prints | Expected no: the skill draws the line once and lists the ways (AR31), as designed |
| S4 | The agent can run `/context` itself | Expected no: it suggests it, as agreed |
| S5 | `allowed-tools: Bash(luma-hud *)` lets every `luma-hud` command run unprompted | Name each command in the field |
| S6 | `claude plugin eval` can run a scripted conversation against a personal skill in a throwaway home | Scenarios tried by hand, transcripts read |

## Choices

The plan's own choices, one at a time.

| # | Status | Choice | Lean | Weighed |
|---|---|---|---|---|
| 1 | Open, lean | **Where one-session changes live** | The state folder, a file per session, `sessions/<id>.toml`, in `config.toml`'s own keys, so `set`'s checks serve both. Stale files removed by the commands a person runs, never by `render` | Inside `state.json`, one file for all sessions; `render` removing them, which costs every update |
| 2 | Open, lean | **When an everywhere change was made** | `set` and `unset` record each key's time in `state.json`. A key edited by hand in `config.toml` has no time, so a session's change to it still wins | Taking `config.toml`'s modified time for every key, which lets one hand edit end every session's changes |
| 3 | Open, lean | **Where the last update lives** | The cache folder, a file per session, written only when the input or width changes; removed with the session's changes, by `session.keep_for` | Its own, shorter time, per R12's "sessions still open"; the state folder, though losing it loses nothing |
| 4 | Open, lean | **What `print` replays** | The harness's input and width as `render` got them; Git and the rest collected again now, so the line is current | Everything frozen as drawn, which can show a branch already left |
| 5 | Open, lean | **The names `--given` takes** | Segment names, as `segments` and `--labels` show them: `--given git.branch=PROJ-1234-fix-login`, `--given context.tokens=340000` | The harness's own field names, which the agent never sees elsewhere |
| 6 | Open, lean | **How `--why` reads** | Plain text, a line per segment: shown or why not, its color and the condition behind it, the numbers it compared | JSON, for a program; the agent reads text as well, and a person can too |
| 7 | Open, lean | **The name of `segments`' every-setting flag** | `--settings` | `--all`, which reads as every segment; `--verbose` |
| 8 | Open, lean | **One release or two** | One, v0.5.0, once the skill works end to end; the slices land on `main` before it | v0.5.0 the commands, v0.5.1 the skill: a release of commands no one is told how to use |
| 9 | Open, lean | **How the skill is tested** | Scenarios run by hand before the release, through `claude plugin eval` if S6 says yes; not in CI, which would need an account and spends tokens | In CI on every push |
| 10 | Open, lean | **The design's status before the skill is written** | The maintainer moves design.md to `provisional` before slice 6, as a segment group's design is before it is built | Building from `draft` |
| 11 | Open, lean | **Where the new commands are recorded** | Amend ADR-0021, which already holds `print` and `--session`, with `--labels`, `--why`, `--columns`, `--given` and `segments` | A new record for them |
| 12 | Open, lean | **The plugin's marketplace** | The files in this repository in v0.5; listing it anywhere is an outward step, asked at the release | Listing it in v0.5 |
| 13 | Open, lean | **What the pipeline's check compares** | Front matter says the design version built, `implemented: 2 (v0.4.1)`, since today it holds only the release; designed in slice 1 | Comparing against the changelog's latest entry |

## Also needed, from earlier

| What | Where it lands |
|---|---|
| The glossary's *Segment* wording, the catalog's *Detached HEAD* | Waiting on the maintainer; not blocking |
| New terms the build may need, such as a *one-session change* | Shown for approval when first needed |
| `docs/README.md` had no row for `agent-interface/` or `presets/` | Added with this plan |
