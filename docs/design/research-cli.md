# Command line research

What `luma-hud` looks like on the command line: every command, what it
does, which release brings it, and the alternatives weighed. Agreed with
the maintainer on 2026-12-17. **Draft.** Nothing here binds until a
decision record adopts it; the command-line record that follows is to be
written from this.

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
| Settings | `hud set <key> <value>` | Sets any setting, by the key written in the file | v0.3 |
| | `hud unset <key>` | Back to the built-in default | v0.3 |
| | `hud settings` | Every effective setting, and the file each came from | v0.3 |
| Views, the core loop | `hud toggle` | Flips between slim and full, whichever is showing | v0.4 |
| | `hud full [name \| next \| prev]` | Shows a full view | v0.4 |
| | `hud slim [name \| next \| prev]` | Back to a slim view | v0.4 |
| | `hud views` | Lists every view, its kind, and which are defaults | v0.4 |
| | `hud print [view]` | Prints a view here, once; the one now showing by default | v0.4 |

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

## Views: the kind is the command

```
hud full                the full view last open in this session; full.default if none
hud full next           tab to the next full view
hud full prev           tab back
hud full git            jump to full.git
hud full default        jump to whatever full.default names

hud slim                back to the slim view in use this session
hud slim next           the next slim view, for this session
hud slim minimal        slim.minimal, for this session
```

- **The kind is the command, noun then verb**, the style guide's shape,
  like `gh pr list`. "Slim" and "full" already say what you get.
- **`hud full` resumes**: it opens the full view last open in this session,
  and `full.default` when none has been. `default` means what a session
  opens first, not every time. Agreed with the maintainer.
- **`hud slim` returns** to the slim view in use this session: the default,
  unless switched with `hud slim <name>`.
- **Switching is for now; defaults are settings.** `hud slim minimal`
  changes this session only; `hud set slim.default slim.minimal` changes
  the default.
- **Reserved view names:** `next`, `prev` and `default`, so no view is
  named `full.next`.
- **`hud toggle` flips**, whichever is showing: from a slim view to the
  full view last open in this session (`full.default` if none), and from a
  full view back to the slim view in use. Its goal differs from `full` and
  `slim`, which say where to go: it is the command to bind to a key, where
  you cannot know which is up. Likely the most used of all. Added at the
  maintainer's suggestion.
- **`hud views` is the one list**: every view, its kind, and which are
  defaults. Not `hud slim views`: `views` would become another reserved
  name, and `hud slim <name>` would read as opening a view called "views".
  A filter, `hud views --kind slim`, can come if the list grows long.

  ```
  $ hud views
    slim.core       slim   default
    slim.minimal    slim
    full.overview   full   default
    full.git        full
    full.context    full
  ```
- **Per-session state** lives in the state directory (ADR-0008), removed
  when the session ends.

**Open:** which session a command typed in a shell acts on. Likely the most
recent session in this project, or one named by a flag; the same question
`print` raises in [research-lines.md](research-lines.md).

## Settings: `set`, `unset`, `settings`

```
hud set slim.default slim.minimal              the default slim view
hud set full.default full.git                  the full view a session opens first
hud set layout.separator.default "│"           the separator
hud set slim.default slim.minimal --project    for everyone on this project
hud unset slim.default                         back to the built-in default
hud settings                                   every effective setting and its file
```

One verb sets any setting, by the same key written in the file: the part
path idea at work. Where it writes, per ADR-0008:

| Command | Writes | Affects |
|---|---|---|
| `hud set <key> <value>` | `~/.config/luma/luma-hud/config.toml` | You, in every project |
| `hud set <key> <value> --project` | `.luma/config/luma-hud.toml`, under `[defaults]`, committed | Everyone on the project, as a suggestion each can override |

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

## Help in v0.1

```
A heads-up display for your AI agent.

USAGE
  luma-hud <command> [flags]

GETTING STARTED
  install           Show Luma HUD in Claude Code's status line
  doctor            Check the setup and explain the last failure
  uninstall         Remove Luma HUD from Claude Code's status line

FOR THE HARNESS
  render            Print the status line from the harness snapshot on stdin

FLAGS
  --help            Show help for command
  --version         Show version

EXAMPLES
  $ hud install
  $ hud doctor

LEARN MORE
  Use `hud <command> --help` for more about a command.
  https://github.com/LumaWorkshop/luma-hud
```

No *Core* group yet: nothing in v0.1 is used often. Core arrives with
`full`, `slim` and `print` in v0.4. The tagline is the README's, word for
word, as the style guide asks.

## What doctor prints

The Luma family's doctor shape, so every tool's reads the same:

```
RESULT     CHECK                FOUND
[problem]  status line          not set up
                                Fix it with: luma-hud install
[skipped]  luma-hud command     no Luma HUD status line to check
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
| `switch` | `hud switch` to flip, `hud switch full git` to jump | One more word on the most-typed commands; a bare `switch` reads as "switch to what?", and in `git switch` it is an error; verb then noun then verb breaks the noun-then-verb shape |
