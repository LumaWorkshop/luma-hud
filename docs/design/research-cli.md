# Command line research

What `luma-hud` looks like on the command line: every command, what it
does, and the alternatives weighed. Agreed with the maintainer on
2026-12-17. **Draft.** Nothing here binds until a decision record adopts it.
It was adopted as ADR-0016, now superseded by ADR-0021 with the pivot
([mvp-pivot-proposal.md](mvp-pivot-proposal.md)). *Brought up to the pivot on
2026-12-18: what was superseded is summed up in Dead ends; which release
brings each command is the [release plan](release-plan.md)'s.*

Terms are the [glossary](../glossary.md)'s. The rules this follows are in
[docs/policy](../policy/): the [command-line style
guide](../policy/command-line-style-guide.md), [output
patterns](../policy/output-patterns.md) and [exit
codes](../policy/exit-codes.md), adopted by ADR-0006. The executable is
`luma-hud`; a person types `hud` (ADR-0005). Examples below use `hud` where
a person types it and `luma-hud` where a machine runs it.

## The command set

| Group | Command | Does | Release |
|---|---|---|---|
| For the harness | `luma-hud render` | Reads the harness snapshot on standard input, prints the composite, always exits 0 (R9). What Claude Code runs on every update. | v0.1 |
| Getting started | `hud install` | Points Claude Code's status line at Luma HUD, and prints what it changed | v0.1 |
| | `hud uninstall` | Removes that entry, restoring what was there before | v0.1 |
| | `hud doctor` | Checks the setup, explains the last failure, and gives the command that fixes each problem | v0.1 |
| | `hud help`, `--help`, `--version` | Help and version | v0.1 |
| Settings | `hud set <key> <value>` | Sets any setting, by the key written in the file, for every session; `--session <id>` for one (v0.5) | v0.3 |
| | `hud unset <key>` | Back to the built-in default | v0.3 |
| | `hud settings` | Every effective setting, and the file each came from | v0.3 |
| Seeing | `hud print` | Prints the composite here, once, as `render` would; with `--with` and `--without`, what a change would look like ([ADR-0021](../decisions/ADR-0021-the-command-line-and-the-skill-that-drives-it.md)) | v0.5 |
| Views and presets | Not yet named | List views and presets, save and load a view, apply a preset, choose the starting point ([ADR-0018](../decisions/ADR-0018-views-are-saved-settings-and-segment-groups-lay-out-the-composite.md)) | v0.6 |
| Debugging | `hud debug on [--for <duration> \| --until-off]` | Logs every update Claude Code sends, for an hour unless told otherwise | v0.1.5 |
| | `hud debug off` | Turns it off, keeping what was logged | v0.1.5 |
| | `hud debug status` | Whether it is on, until when, where the log is, and the last few updates | v0.1.5 |

v0.1 is deliberately small: render, install, uninstall, doctor and help.

## Rendering: `luma-hud render`

The style guide says the bare command prints help, so rendering has a
subcommand of its own. The harness's settings entry:

```json
{ "statusLine": { "type": "command", "command": "luma-hud render" } }
```

It is not for people, so help lists it under its own heading, *For the
harness*. "Show me the current HUD output" is `hud print`, a different
command.

## Views, presets and sessions

Replaced with the pivot: slim and full views, and switching between them,
are in *Dead ends*, *Superseded by the pivot*. What replaced them is
decided in the records, not here: views as saved settings and presets
beside them ([ADR-0018](../decisions/ADR-0018-views-are-saved-settings-and-segment-groups-lay-out-the-composite.md)),
and the commands, `print`, `--session` and the skill that drives them
([ADR-0021](../decisions/ADR-0021-the-command-line-and-the-skill-that-drives-it.md)).

**Answered, 2026-12-18:** which session a command acts on. A change applies
to every session unless `--session <id>` names one; the skill passes the
session's id, and a command typed by hand changes every session
(proposal, P3 and P12).

**Agreed with the maintainer, 2026-12-18:** a setting is saved into a
named view with `--view`, as `luma-hud set --view focus
context.percent.color_when warn`. The agent runs it once per view when a
person asks for a change in several (proposal, G11). How a list value such
as `["unknown", "critical"]` is typed, and whether `unset` takes `--view`
too, are designed with views (roadmap, phase 7).

## Settings: `set`, `unset`, `settings`

```
hud set layout.separator.default "│"           the separator
hud set log.max_size 500MB                     the log's size
hud set layout.separator.default "│" --project for everyone on this project, later
hud unset layout.separator.default             back to the built-in default
hud settings                                   every effective setting and its file
```

One verb sets any setting, by the same key written in the file. Where it
writes, per ADR-0008:

| Command | Writes | Affects |
|---|---|---|
| `hud set <key> <value>` | `~/.config/luma/luma-hud/config.toml` | You, in every project |
| `hud set <key> <value> --project` | `.luma/config/luma-hud.toml`, under `[defaults]`, committed | Everyone on the project, as a suggestion each can override |

**`--project` waits.** v0.3 reads only the built-in defaults and your own
`config.toml`; the project file and `--project` come later, together with
the per-project override, so a project's suggestion never silently beats
yours. Agreed with the maintainer on 2026-12-17
([research-settings.md](research-settings.md), S3).

Editing the files by hand works too; the renderer re-reads them on every
update.

## Installing: global and per project

| What | Global | Per project |
|---|---|---|
| The binary | Always global: `go install` in v0.1, a package later | |
| Claude Code's status line entry | `hud install` writes `~/.claude/settings.json`: every project | `hud install --project` writes `.claude/settings.json`, committed, for the team. `hud install --local` writes `.claude/settings.local.json`: this project, just you. |
| Luma HUD's own settings | `~/.config/luma/luma-hud/config.toml` | `.luma/config/luma-hud.toml`, committed |

- **`--project` has a catch:** teammates without the binary see Claude
  Code's own error. `hud install --project` says so when it runs.
- **Another status line already set:** `hud install` refuses rather than
  overwriting, and prints the command that replaces it, `hud install
  --replace`, which keeps a copy of the old entry for `hud uninstall` to
  restore. Agreed with the maintainer on 2026-12-17, following the style
  guide's "refuse rather than warn".
- `hud install` never creates `.luma/` in a project (ADR-0008).

## Debugging: `hud debug`

**Agreed with the maintainer on 2026-12-17**, each part named in turn.
Built so a bug that comes and goes, such as cost showing for a subscriber
for one update, can be seen in what Claude Code actually sent.

### The commands

| Command | Does |
|---|---|
| `hud debug on` | Turns debug mode on for an hour |
| `hud debug on --for 3h` | For a length of its own: `30m`, `3h`, `2d` |
| `hud debug on --until-off` | With no expiry; `status` says so plainly |
| `hud debug off` | Turns it off, keeping what was logged |
| `hud debug status` | Whether it is on, until when, where the log is, and the last few updates |

```
$ hud debug on
Debugging is on, until 18:31
  logging to ~/.local/state/luma/luma-hud/log/

$ hud debug status
Debugging is on, until 18:31
  logging to ~/.local/state/luma/luma-hud/log/

  17:34:02  Opus 5.5 (medium) ▓▓░░░░░░ 25% | $11.65
            usage windows: none, context: known, cost: 11.65
  17:34:01  Opus 5.5 (medium) ▓▓░░░░░░ 25% | 5h 41%
            usage windows: 5h, 7d, context: known, cost: 11.65

$ hud debug status
Debugging is off, since 18:31

Turn it on with:
  hud debug on
```

A second `hud debug on` replaces the expiry. Since v0.3 the setting
`debug.for` changes the default.

### State only

**No flag on `render`, and no environment variable.** Nobody types
`render`: Claude Code runs it. Either switch would live in Claude Code's
settings entry, a persistent switch hidden in another tool's file, which
[configuration-precedence](../policy/configuration-precedence.md) warns
against ("state nobody remembers setting"). One way to do one thing.
`--for` and `--until-off` are flags on the command that *writes* the
state, so they persist nothing by themselves.

### It expires

`hud debug on` writes the moment it stops, `until`, in UTC. Nothing runs
in the background, so `render` checks the clock on each update and stops
logging at debug level once `until` has passed. An hour by default: long
enough to reproduce a bug in normal use, short enough that forgetting to
turn it off costs little. Unusual for a debug switch, and kept on
purpose: the log holds paths and project names, and a forgotten switch
would log them for weeks while the status line looks normal.

| Stored | Each update | Why not |
|---|---|---|
| **`until`** (agreed) | `now < until` | |
| `since` and a duration | `now < since + duration` | One more step, two fields that can disagree |
| The file's modified time | `now < modified + 1h` | Breaks when the file is copied, restored or touched |
| `on: true` | While present | Never stops by itself |

### Where it is kept

ADR-0008 keeps one state file per concern, because `render` writes from
every session at once. **Agreed: state that only hand-run commands write
shares one file, `state.json`; what `render` writes stays separate.** A
person runs one command at a time, so those writes never race; `render`'s
would, and would rewrite everything on every update.

```
~/.local/state/luma/luma-hud/
  state.json               written by commands: debug's until, install's replaced status lines
  last-failure             written by render (exists)
  sessions/<id>.json       written by render and the settings and view commands: the view
                           loaded, one-session changes, render's last update (from v0.5)
  log/                     written by render, at most 100 MB in all
    <session-id>.jsonl     a session's log
    <session-id>.1.jsonl   its earlier part, rotated at 10 MB
```

- **`state.json`, not `store.json`:** it lives in the XDG *state*
  directory and holds what ADR-0008 calls state, decisions that deleting
  would lose. `install.json` moves into it; `install` reads an old
  `install.json` once and folds it in. Written whole to a temporary file,
  then renamed, so a crash never leaves it half-written.
- **One log per session, with levels.** Each line has a `level` from the
  start. Debug mode turns on the `debug` level: one line per update.
  `info` and `warning` lines come when something writes them, probably
  Git missing its deadline in v0.2. So "debug" means one thing, the mode
  that turns on the debug level, and the log needs no redesign later.
  Whether `last-failure` joins the log is decided then.
- **A debug line** uses the glossary's words: the `composite` exactly as
  printed, color codes included, the `harness_snapshot`, and why each of
  the `segments` showed or hid.

```
{"time":"…","level":"debug","msg":"update","composite":"Opus 5.5 (medium) ▓▓░░░░░░ 25% | $11.65","harness_snapshot":{…},"segments":{"cost":"shown: no usage windows"}}
```

- **The whole `log/` folder is kept under 100 MB.** Each session writes
  its own file, so sessions never share one and need no lock. A file
  rotates at 10 MB, so none grows huge. Whenever a new file appears, from
  a new session or a rotation, `render` adds up the folder's sizes and
  removes the oldest files until it is under 100 MB. No age rule: the cap
  is the only removal, and it is a hard bound however many sessions run.
  The cost: an ordinary update only appends a line and asks the open file
  its size, which the system already knows; pruning lists tens of files,
  well under a millisecond, and runs only when a file appears; about 40
  lines of Go, no locks, no background process. If two sessions prune at
  once, one extra old file may go, which is harmless.

  | Session | Updates in an hour | Data in an hour |
  |---|---|---|
  | Quiet | about 1,000 | about 3 MB |
  | Busy | about 3,600 | about 15 MB |
  | Worst case | about 11,000 | about 50 MB |

  So 100 MB holds about two worst-case hours of debugging, or thousands
  of small warning logs once they exist. **The total size is the only
  limit that matters**; the number of files is no concern. 100 MB is the
  default, a setting since v0.3, `log.max_size`, such as
  `hud set log.max_size 500MB` (agreed 2026-12-17). The 10 MB per file is
  internal, not a setting: a tenth of the cap, so it scales with it. Estimates: the line size, 2 to 5
  KB, and the update rate are unmeasured, and the first real use of debug
  mode measures both. On the roadmap's *To revisit*.
- **Privacy.** The log holds paths, session ids and project names, so it
  stays on the machine. Turning a line into a test fixture means scrubbing
  it first (CLAUDE.md, *Privacy*); a later `hud debug fixture <time>`
  could do that, closing a gap in testing with real sessions.

### `status`, not `show`

`status` carries the promise of "the current state, briefly", as in `git
status`, and pairs with on and off; `show` means one thing in depth in the
style guide. The top-level `hud status` stays dropped (*Dead ends*); this
is the distinct meaning it was waiting for, under its own noun.

### Precedence, for later

With debug as state only, nothing competes with it. The lean, for when
per-session state, such as a change made for one session, first meets
config: flag, then environment, then state, then config, then defaults. The latest deliberate act beats a
standing preference, and a per-run override beats both.

## Help

As of v0.3:

```
A heads-up display for your AI agent.

USAGE
  luma-hud <command> [flags]

GETTING STARTED
  install           Show Luma HUD in Claude Code's status line
  doctor            Check the setup and explain the last failure
  uninstall         Remove Luma HUD from Claude Code's status line

SETTINGS
  settings          Show every setting and where its value came from
  set               Change a setting, in your config.toml
  unset             Put a setting back to its default

DEBUGGING
  debug             Log every update Claude Code sends, to find a bug

FOR THE HARNESS
  render            Print the status line from the harness snapshot on stdin

FLAGS
  --help            Show help for command
  --version         Show version

EXAMPLES
  $ luma-hud install
  $ luma-hud doctor

LEARN MORE
  Use `luma-hud <command> --help` for more about a command.
  https://github.com/LumaWorkshop/luma-hud
```

No *Core* group yet: nothing is used often enough to lead the help. Which
commands earn one is decided when they are used often, not planned here.
The tagline is the README's, word for word, as the style guide asks.

## What doctor prints

The Luma family's doctor shape, so every tool's reads the same:

```
RESULT     CHECK                FOUND
[problem]  status line          not set up
                                Fix it with: luma-hud install
[skipped]  luma-hud command     no Luma HUD status line to check
[ok]       settings             the defaults; no config.toml
[ok]       last render          no failure recorded

1 problem found, and 0 warnings.
```

- **Results are bracketed words**: `[ok]` green, `[warning]` yellow (it
  matters, but Luma HUD still works), `[problem]` red (it cannot work
  properly), `[skipped]` dim (could not be checked, with why). Color only
  on a terminal, never under `NO_COLOR`.
- **A fix sits under the row it fixes**, as a command that runs as written.
- **One summary line**: "N problems found, and M warnings.", "All checks
  passed, with N warnings." or "All checks passed."
- **It exits 1 when there are problems** (the exit codes below).

## Exit codes

One set for the tool, per the exit-codes policy:

| Code | Means | Example |
|---|---|---|
| 0 | Fine | `render`, always; `doctor` finds nothing wrong |
| 1 | Refused, or problems found | `doctor` found problems; `install` refused to overwrite another status line |
| 2 | Could not run | A bad flag; an unreadable file |

## Dead ends

Weighed and dropped on 2026-12-17.

| Dropped | Was | Why |
|---|---|---|
| `view` and `show` as verbs | `hud view cost`, `hud show cost` | Ambiguous: show where, in the HUD or here? |
| `view use` and `view print` | `hud view use full.git` | Superseded by kind-as-command and `print` |
| `expand`, `collapse`, `next`, `close` | Flat verbs for full views | `hud full` is expanding and `hud slim` is collapsing; the kind says it better |
| `nav` | `hud nav next`, `hud nav expand` | An extra word on the most-typed commands, and an abbreviation |
| `show full`, `show slim` | `hud show full next` | `show` is ambiguous, and the kind alone suffices |
| `next full`, `prev slim` | Verb then kind | Kind then verb matches the style guide and reads better |
| `status` | `hud status` | Overlaps `doctor` and `settings`; can return later with a distinct meaning |
| `use <view>` | `hud use full.git` | Covered by `hud full git` |
| A default flag on switching | `hud slim minimal --default` | A second path to one setting, and `--default next` would save a relative step |
| `set-default` | `hud set-default slim minimal` | A compound verb for one kind of setting |
| `settings set` | `hud settings set slim.default …` | Longer than needed; the key already says what is set |
| `hud full` always opening the default | | Re-navigating every time; resuming the last view in the session is what people want |
| `hud slim views`, `hud full views` | A list per kind | `views` would become a reserved name; five views fit one list |
| `--force` for replacing a status line | `hud install --force` | Says nothing about what is forced, tends to grow into "skip every check", and promises danger where the act is safe: the old entry is kept and `uninstall` restores it |
| `luma-hud render --debug`, `LUMA_HUD_DEBUG` | Debugging switched on in Claude Code's settings entry | A switch that persists inside another tool's file, and a second way to do what `hud debug on` does; dropped for state only on 2026-12-17 |
| `hud debug show` | The log, in depth | `status` says whether it is on and shows the latest; `show` means one thing in depth |
| `debug/` and `debug.json` | A folder of debug records, and a switch file of its own | "Debug" would mean both a folder and, once logs have levels, a level; the switch joins `state.json`, the records the leveled log |
| One state file for everything | `state.json` holding the log and per-session state too | `render` writes from every session at once: it would need locking, rewrite megabytes per update, and a bad write would lose everything (ADR-0008) |
| Rotating at 200 lines, keeping one | | Lines vary from 100 bytes to 5 KB, and a busy hour would rotate past the bug |
| Ten files kept per session, removed after 30 days | Each session's log capped on its own, old sessions removed by age | Agreed, then replaced: the cap was per session, so the total had no bound but age, and an age rule is one more thing to explain |
| One shared log for every session | `log/luma-hud.jsonl` and ten rotated files | Many sessions write at once, so rotation would need a lock; per-session files need none |
| Ten log files in all | Per-session files, the oldest removed past ten files | The maintainer's idea, and nearly the agreed one; but ten tiny warning logs would fill every slot, so the cap went by size instead |
| `switch` | `hud switch` to flip, `hud switch full git` to jump | One more word on the most-typed commands; a bare `switch` reads as "switch to what?", and in `git switch` it is an error; verb then noun then verb breaks the noun-then-verb shape |

### Superseded by the pivot, 2026-12-18

Slim and full views were replaced by facets, segments shown never, always or
when relevant, and views as saved settings
([mvp-pivot-proposal.md](mvp-pivot-proposal.md), ADR-0017 to ADR-0021).
The commands for them went with them:

| Dropped | Was | Why |
|---|---|---|
| The kind as the command | `hud full`, `hud slim`, `next`, `prev` | No slim or full views to switch between |
| `hud toggle` | Flip between slim and full | Nothing to flip |
| Reserved view names | `next`, `prev`, `default` | Views are named by a person; the starting point replaced `default` |
| Views listed by kind | `hud views`, with slim and full | Views and presets are listed together instead (ADR-0018) |
| `hud print [view]` | Print a named view | `print` shows the composite, or a change with `--with`, and takes no view (ADR-0021) |
| Per-session view memory | The slim view in use and the full view last open | Per-session state now holds the view loaded and one-session changes (ADR-0008) |
