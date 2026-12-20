# The agent interface: plan

How v0.5 is built: what ships, in what order, how each piece is checked,
and the choices behind it. Step 6 of [work.md](work.md). What the agent
must do is in [purpose.md](purpose.md), how it works in
[design.md](design.md), what was agreed in [research.md](research.md).

**Round 2, 2026-12-19.** Round 1 settled the choices, below; round 2
folded them into the build. The build order and the spikes approved by
the maintainer on 2026-12-19.

## What v0.5 ships

| Piece | What a person gets | Requirements |
|---|---|---|
| One-session changes | `set` and `unset --session <id>`: a change for one session, kept through resume, until something is changed everywhere (choices 1, 2) | AR4, ADR-0021 |
| `print` | Your status line drawn here, once, as `render` would draw it now: `--last`, `--session`, `--with`, `--without`, `--columns`, `--given`, `--labels`, `--frozen`, `--from` (choices 4, 5) | AR3, AR9, AR11, AR32, R45 |
| `explain` | Why the line looks as it does: what each notable piece means, why it is colored, what is hidden and when it will show, what changes next; one piece by name; `--all` (choice 6) | AR14, AR37 |
| `segments` | Every segment, by facet: whether it is on, how it looks, what it shows; `--filter facet=`. `settings` gains the same filter (choice 7) | AR12, AR13 |
| The skill `hud` | `skills/hud/`: `SKILL.md`, `style.md`, `examples.md`, `vocabulary.md`; installed by `hud install`; a plugin beside it, with a line in the README (choice 12) | AR1 to AR38, but views and noticing |
| The pipeline, step 7 | `scripts/check` warns when a design is ahead of its code; a recipe agents follow; each segment's plain words in the code | research-knowledge.md |

**Not in v0.5:** views and presets (v0.6), stubbed in the skill; noticing
(AR26); `hud undo`; coloring the branch; a `/hud` shortcut; `explain` as
JSON (roadmap, *After the MVP*).

## Build order

Each slice lands on `main` on its own, after `scripts/check`, so the live
status line never sees half a feature. A slice that touches `render` is
measured against R7 before it lands. One release at the end, v0.5.0
(choice 8).

| # | Slice | What is built | How it is checked |
|---|---|---|---|
| 0 | **Spikes** | Nothing in the code. The questions the build depends on, tried in a scratch setup, answers recorded in research.md, *Findings*: see *Spikes* | Each answered yes or no, with what was seen, shown to the maintainer |
| 1 | **The pipeline** (step 7) | Designed with the maintainer first, choice 13 with it. Then: the check in `scripts/check`; the recipe in a document; each segment's plain words in the code: a short name, for labels, and what it is and means, for `segments` and `explain` | The check warns on a design marked ahead of its code, and is quiet today; a test that every segment has both |
| 2 | **The last update** (6b) | `render` keeping each session's last update, a JSON file in the cache folder named by session id: what the harness sent, the width, what it looked up, such as Git, and the time; written only when something changed (choice 3) | R7 measured before and after; a test that an unchanged update writes nothing |
| 3 | **One-session changes** (6a) | `--session` on `set` and `unset`, writing `sessions/claude-code/<id>.toml` in the state folder, with the project read from the last update (choice 1); `render` using a session's file when it is newer than `config.toml`, whole, and a session change after an everywhere one starting the file fresh (choice 2); renewing a kept session's time `settings --session <id>`, showing a session's own changes (choice 14); removal once the transcript is gone, else after `session.keep_for` (choice 3) | Go tests: set for a session, then everywhere, and the session goes back to everywhere; a later session change starts fresh, the earlier one gone; resume keeps it; another session is untouched; a session whose transcript is gone is removed, and one with no transcript after 30 days |
| 4 | **`print`** (6c) | `--last`, `--session`, `--with`, `--without`, `--columns`, `--frozen`, `--from`; Git looked up fresh unless `--frozen` (choice 4); no color codes unless its output is a terminal (spike S3); names the session it drew and the line count. It reuses `render`'s code, never a copy | Go tests: `print --frozen` draws what `render` drew; `--with` changes nothing on disk (R45); `--from` a fixture draws the same on any machine. The release check adds `print --last` after `render`, expecting the same line |
| 5 | **What the agent reads** | `print --given` with segment names (choice 5), `--labels` (the anatomy, D2's layout); `explain`, `explain <segment>`, `--all`, with `print`'s session flags (choice 6); `segments` and `settings` with `--filter facet=` (choice 7) | Go tests: the anatomy's carets sit under each piece, on one, two and three lines; `--given git.branch=…` cuts as git_overview's design says; `explain` names why a piece is colored, when a hidden one will show, and what changes next |
| 6 | **The skill** | The four files, from the provisional design (choice 10) and the agreed answers; `vocabulary.md` by generate, assemble, review; views and presets as stubs | The free checks in `scripts/check` (choice 9): every command and flag the skill names exists; each command in `examples.md` runs against a fixture and prints what it shows; `vocabulary.md` matches the glossary; the files and their front matter are valid. The maintainer reads each file |
| 7 | **Installing it** | The skill built into the program; `install` writes it, `--no-skill`, `--project` and `--local`; `uninstall` removes only its own; `doctor` warns on a mismatch; the allowed-commands rule for `luma-hud` (choice 15); `.claude-plugin/` at the root, and the README's line (choice 12) | Go tests in a throwaway home: install, upgrade, uninstall, mismatch |
| 8 | **The skill tried** | `scripts/skill-test`, run only when the maintainer chooses (choice 9); the long test, every scenario, once before v0.5.0; then the maintainer uses it, which is the design's review (choice 10) | Outcomes checked by the script, transcripts read by the maintainer; `design.md` brought in line with what was built |
| 9 | **Release v0.5.0** | README, `setup.md`, the roadmap, the release plan, the requirements, R12 reworded (choice 3); the release check; ADR-0021 already amended (choice 11) | Asked for before tagging, as every release, with whether to run `scripts/skill-test` first |

The order puts the risky unknowns first (0), then what everything else
reads (1, 2, 3), then the commands, so the skill is written against
commands that exist. The last update comes before one-session changes,
since `set --session` learns the session's project from it, and removal
its transcript.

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
| S6 | `claude plugin eval` can run a scripted conversation against a personal skill in a throwaway home | `scripts/skill-test` drives `claude -p` itself |
| S7 | Claude Code's `transcript_path` is filled in on every update and points at the session's file | Removal falls back to `session.keep_for` for Claude Code too |

## Choices

The plan's own choices, settled one at a time in round 1.

| # | Status | Choice | Lean | Weighed |
|---|---|---|---|---|
| 1 | Agreed 2026-12-19 | **Where one-session changes live** | A file per session, named by its session id, in `~/.local/state/luma/luma-hud/sessions/claude-code/<id>.toml`: the harness's own id, so a session found on either side finds the other. The project written inside, not in the path, as comment lines at the top with its transcript, `# project:` and `# transcript:`, since a `project` key would clash with the `[project]` settings table (found building slice 3), since every command knows the session id and only `render` knows the project. TOML, `config.toml`'s own keys, so `set`'s checks and `render`'s reading serve both: what a person decided is TOML, what the program keeps for itself is JSON. Stale files removed by the commands a person runs, never by `render`. Agreed with the maintainer | A folder per project, as `~/.claude/projects/` has, the maintainer's first idea: easy to browse, but `set` would have to learn the project from `render`'s last update, which is cache, and long or moved paths need care; one file for every session inside `state.json`, which two agents would both rewrite; JSON, a second reader and writer for the same keys; `render` removing stale files, which costs every update |
| 2 | Agreed 2026-12-19 | **Which wins, a session's changes or everywhere** | One time per file: `config.toml`'s modified time, and each session file's. The newer wins, as a whole: a session with its own changes uses them until something is changed everywhere, then goes back to everywhere, never a mix, as a session will be on one view or another in v0.6. A session change made after an everywhere change starts its file fresh, so changes that lost never come back. No times per key; a hand edit to `config.toml` counts through the file's time. Agreed with the maintainer | A time per key, recorded by `set` and `unset`, so an everywhere change ends only that key's session change: more code, for a case a session on its own composite does not have; hand edits then needed their own handling |
| 3 | Agreed 2026-12-19 | **Where the last update lives** | The cache folder, `~/.cache/luma/luma-hud/sessions/claude-code/<id>.json`, named as in choice 1: what the harness sent `render`, the width and the time. Written only when something in it changed. Removed with the session's changes once the harness's transcript for the session, Claude Code's `transcript_path`, no longer exists, since the session can then never be resumed; this follows Claude Code's own cleanup. When a harness gives no transcript, after `session.keep_for`, 30 days, one setting for both. Removed by the commands a person runs, never by `render`; R12 reworded to match. Agreed with the maintainer, the transcript rule raised by them the same day | A shorter time of its own, such as a day, as R12 asks; the state folder, though losing it loses nothing |
| 4 | Agreed 2026-12-19 | **What `print` replays** | Fresh: the harness's part, such as the model, context and cost, from the last update, since nothing newer exists; Git and the rest Luma HUD looks up itself collected again now, so the agent shows the branch the person is on. Agreed with the maintainer. Also, for testing, agreed the same day: `render` keeps what it looked up, such as Git, in the last update; `print --frozen` draws exactly what `render` drew, looking nothing up; `print --from <file>` draws from a saved last-update file, static on any machine, for tests, the release check and bug reports, with `--given` on top; fixtures from real sessions scrubbed before they are committed | Everything as it was at the last update, which can show a branch already left |
| 5 | Agreed 2026-12-19 | **The names `--given` takes** | Segment names, as `segments` and `--labels` show them: `--given git.branch=PROJ-1234-fix-login`, `--given context.tokens=340000`. Agreed with the maintainer | The harness's own field names, which the agent never sees elsewhere |
| 6 | Agreed 2026-12-19 | **Where "why does it look like that" is answered** | A command of its own, `hud explain`, not a flag on `print`: it answers a different question, why the line looks as it does right now, and prints reasons, not a line. `hud explain context.tokens` narrows to one piece. It takes `print`'s session flags: `--session`, `--last`, `--given`, `--frozen`, `--from`. Agreed with the maintainer. Why it exists: some of the answer to "why is that amber?" exists only inside Luma HUD while it draws, such as where Claude Code compacts, how much is left, whether usage is on pace, and the color a warning is in the person's scheme; without it the agent would guess. What it prints, agreed with the maintainer the same day: plain sentences, grouped by segment group, each piece's look and the facts behind it, which the agent can pass on and a person can read; `--all` explains every piece. With no flag, what is notable now, colored or cut, and what the person cannot see coming: what is hidden and when it will show, such as the seven-day window once off pace, and what will change next, such as the tokens turning critical (red) at 40K left; for each, what the piece is and what it means, from its plain words, when auto shows it, and why it is colored. Agreed with the maintainer |  `print --why`, first agreed in step 5: `print` would then print something that is not a line; `help`, which is the same for everyone and cannot know the session; JSON output, which a person cannot skim, on the roadmap's *After the MVP* for when a program needs it; a table, a block per piece, or reasons under the line, which read as `settings` printed again |
| 7 | Agreed 2026-12-19 | **Every setting of each segment** | No flag on `segments` for it: `settings` already prints every setting, its value and where it came from. `settings` gains `--filter facet=`, as `segments` has, so the agent can ask for one facet's settings. Each command keeps one job: `segments`, what the line could show; `settings`, what each setting is set to. Agreed with the maintainer | A flag on `segments`, named `--settings`, `--all` or `--verbose`, which printed `settings` again |
| 8 | Agreed 2026-12-19 | **One release or two** | One, v0.5.0, once the skill works end to end; the slices land on `main` before it. The commands exist for the agent, so a release of them alone would hand people things no one has told them how to use. Agreed with the maintainer | v0.5.0 the commands, v0.5.1 the skill |
| 9 | Agreed 2026-12-19 | **How the skill is tested** | Three parts. Free checks in `scripts/check`, so CI runs them on every push: every command and flag the skill names exists; each command in `examples.md` runs against a fixture (`print --from`) and prints what the example shows; `vocabulary.md` matches the glossary; the skill's files and front matter are valid. `scripts/skill-test`, run only when the maintainer chooses, since it uses their quota: never from `scripts/check`, CI or a hook, and an agent asks before running it; as a rule of thumb, run before each release, so an agent preparing a release asks whether to run it; with their own Claude Code login: the critical paths, judged by outcome, never wording (hide for now, hide everywhere, undo, why is that amber, Git on its own line), and a test for each skill bug found; `claude plugin eval` inside it if spike S6 says yes. And one long test before v0.5.0: every scenario through the same script, the maintainer reading the transcripts. Agreed with the maintainer | Scenarios in CI on every push, which needs an account and spends tokens on each run, and fails on wording; a CI job started by hand, which still needs a secret |
| 10 | Agreed 2026-12-19 | **The design's status before the skill is written** | `provisional`, marked by the maintainer on 2026-12-19 after a light skim, not a full review. The skill is built from it; the maintainer reviews the skill by trying it, through the long test and their own use, before v0.5.0, and `design.md` is brought in line with what was built | Kept `draft` until a full read of the design first |
| 11 | Agreed 2026-12-19 | **Where the new commands are recorded** | Added to ADR-0021, which already holds `print`, `--session` and the skill: `explain`, `segments`, `settings --filter`, and `print`'s `--labels`, `--columns`, `--given`, `--frozen` and `--from`, with how one-session changes are kept. The edit shown to the maintainer before it is made. Agreed with the maintainer | A new record for them |
| 12 | Agreed 2026-12-19 | **The plugin** | Its files, `.claude-plugin/`, in this repository in v0.5, and a line in the README with the two commands to add it. Not listed in any directory, such as Anthropic's plugin marketplace, for now. Agreed with the maintainer | Listing it in a directory in v0.5; no word of it in the README, so only those who know the commands find it |
| 13 | Agreed 2026-12-19 | **What the pipeline's check compares** | C: the code records the design version it draws, `DesignVersion` on the segment group, and `tools/designcheck`, run by `scripts/check`, compares it with the design's `version`: recorded downstream, not upstream, so updating the code is what moves it (maintainer). The header keeps `implemented` as the release. A warning, not a failure; designs never built are skipped. With the rest of the pipeline, P1 to P5, in [pipeline.md](../pipeline.md). Agreed with the maintainer | A, `implemented: 2 (v0.4.1)` in the design's header; B, two header fields: both upstream, edited apart from the code they describe |
| 14 | Agreed 2026-12-19 | **Keeping a session's changes through an everywhere change** | Raised by the maintainer: told to keep a session as it is, the agent makes the change everywhere, then re-applies that session's own changes with `set --session`, which starts its file fresh (choice 2) and makes it newer again. No new command or flag. The agent reads a session's changes from `settings --session <id>`, which shows them with *this session* in its FROM column, as it needs for undo too. Revisit if a reason for more of the command line turns up. Agreed with the maintainer | A flag on `set`, `--except-session <id>`, one command that cannot half-happen; a command of its own, `hud session keep <id>`; both, in a `hud session` group with recovering sessions |
| 15 | Agreed 2026-12-19 | **Letting `luma-hud` run without asking, every turn** | Spike S5 found a skill's `allowed-tools` lasts only for the turn that starts it, so a `set` after the person picks a choice would ask. `hud install` adds `Bash(luma-hud *)` to Claude Code's allowed commands, beside the status line it adds, and `uninstall` removes it. For the plugin, which cannot add the rule, the skill tells the agent to start the skill again on a turn where it runs `luma-hud`. Agreed with the maintainer | The skill started again on every such turn, for everyone, which loads its text each time; nothing, and one approval prompt mid-conversation for everyone |
| 16 | Agreed 2026-12-19, built after spike S8 said yes | **Seeing the colors of a line `print` draws** | `print --force-color` writes the color codes even when its output is not a terminal, so a person who types it with `!` sees the line in its colors, such as `! luma-hud print --given context.tokens=140K --force-color`. Claude Code shows color in what `!` prints (S8), so it is built, shipping with the next release (B7). Name agreed with the maintainer; also honouring `FORCE_COLOR=1`, a lean, not built | `--color always`, the clig.dev form, which the maintainer wanted more specific; `--ansi`, jargon; `--escape-codes`, long; drawing a piece in a style class directly, on research.md's *Ideas for later* |

## Also needed, from earlier

| What | Where it lands |
|---|---|
| The glossary's *Segment* wording, the catalog's *Detached HEAD* | Waiting on the maintainer; not blocking |
| New terms the build may need, such as a *one-session change* | Shown for approval when first needed |
| `docs/README.md` had no row for `agent-interface/` or `presets/` | Added with this plan |

## Decided while building

Made by the agent while building, then kept on its recommendation, the
maintainer going with it on 2026-12-19.

| # | Status | Decision | Why |
|---|---|---|---|
| B1 | Agreed 2026-12-19 | The help's SETTINGS heading became **YOUR STATUS LINE**, holding `print`, `explain`, `segments`, `settings`, `set` and `unset` | A fifth heading would pass the style guide's four |
| B2 | Agreed 2026-12-19 | A session's file keeps its project and transcript as `# project:` and `# transcript:` comment lines | A `project` key clashes with the `[project]` settings table |
| B3 | Agreed 2026-12-19 | `print --without key` draws that setting at its default | It mirrors `unset` |
| B4 | Agreed 2026-12-19 | `set --session` refuses `log.max_size`, `debug.for` and `session.keep_for` | They are about Luma HUD itself, not one session's line |
| B5 | Agreed 2026-12-19 | `install --local` writes the skill into the project's `.claude/skills/hud` | Claude Code has no folder of skills for one person in one project |
| B6 | Agreed 2026-12-19 | `print` names the session it drew and its line count on standard error: `session 4f2a91c0, 1 line at 80 columns` | ADR-0021 asks it to name the session and give its line count; standard output keeps only the line |
| B7 | Agreed 2026-12-19 | `print --force-color` waits for the next release, v0.5.1 or v0.6 | Small, and a maintainer's build has it already |

