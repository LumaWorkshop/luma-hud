# Setting up Luma HUD

How to install Luma HUD and show it in Claude Code's status line. To work on
Luma HUD itself, see [maintainers.md](maintainers.md) instead.

## What you need

- **[Claude Code](https://code.claude.com).**
- **macOS or Linux,** on Apple silicon, ARM or Intel.

## 1. Install it

Paste this into a terminal:

```sh
curl -fsSL https://github.com/LumaWorkshop/luma-hud/releases/latest/download/install.sh | sh
```

It prints what it did:

```
Installed luma-hud v0.1.3
  in ~/.local/bin/luma-hud
  checked against checksums.txt
  hud links to it

Luma HUD is Claude Code's status line
  in ~/.claude/settings.json
  runs $HOME/.local/bin/luma-hud render 2>/dev/null || echo 'luma-hud not installed: github.com/LumaWorkshop/luma-hud'
```

- **It downloads the release for your machine** and refuses it unless it
  matches the release's `checksums.txt`.
- **It puts `luma-hud` in `~/.local/bin`**, and `hud` beside it, the short
  name to type. If another `hud` is already on your `PATH`, it leaves `hud`
  out and says so. If `~/.local/bin` is not on your `PATH`, it shows the
  line to add to your shell profile.
- **It makes Luma HUD Claude Code's status line**, by running
  `luma-hud install`; see step 2 for what that does.

The installer is [install.sh](../install.sh) in this repository, short
enough to read first: download it, read it, then run `sh install.sh`.

**To update**, paste the same line again. **To install a particular
version**, such as to go back after a bad release:

```sh
curl -fsSL https://github.com/LumaWorkshop/luma-hud/releases/latest/download/install.sh | LUMA_HUD_VERSION=v0.1.2 sh
```

### With Go instead

If you have [Go](https://go.dev/dl/) 1.27 or later:

```sh
go install github.com/lumaworkshop/luma-hud/cmd/luma-hud@latest
ln -s luma-hud "$(dirname "$(command -v luma-hud)")/hud"
luma-hud install
```

This puts `luma-hud` in Go's bin folder, `$(go env GOBIN)` if you have set
it, otherwise `$(go env GOPATH)/bin`, which must be on your `PATH`. The
second line makes `hud`, the short name to type. The third does step 2.

## 2. What `luma-hud install` does

The installer runs it for you. Run it again yourself to change scope, or
after removing it.

```sh
luma-hud install
```

This sets Claude Code's status line in `~/.claude/settings.json`, keeping
every other setting as it was.

- **It names `luma-hud` by its path relative to your home folder**, such as
  `$HOME/.local/bin/luma-hud render`, so it works whatever Claude Code's
  `PATH` is, and no username is written into the file.
- **If `luma-hud` is ever missing**, on another machine or after removing
  it, the status line says `luma-hud not installed:` and where to get it,
  instead of going blank.
- **If you already have a status line**, it leaves it alone and shows the
  command that replaces it, `luma-hud install --replace`, which keeps a copy
  for `luma-hud uninstall` to put back.
- **For one project instead**: `--project` writes the project's shared
  `.claude/settings.json`, and `--local` its `.claude/settings.local.json`,
  just for you. Teammates without Luma HUD see where to get it.
- **It adds the `hud` skill,** to `~/.claude/skills/hud/` (for
  `--project` and `--local`, the project's `.claude/skills/hud/`), so you
  can change the status line by asking Claude. It also allows
  `Bash(luma-hud *)` in the same settings file, so Claude runs `luma-hud`
  without asking each time. Running install again after an upgrade
  updates the skill. `--no-skill` leaves both out.

**If a dotfiles manager owns `~/.claude/settings.json`**, such as one that
generates it from a template, it may put your old status line back the next
time it runs. Add the entry to its source instead. `luma-hud install` prints
the entry, ready to paste:

```json
"statusLine": {
  "type": "command",
  "command": "$HOME/.local/bin/luma-hud render 2>/dev/null || echo 'luma-hud not installed: github.com/LumaWorkshop/luma-hud'"
}
```

## 3. Check it

```sh
hud doctor
```

It checks the status line Claude Code will use and that it can run
`luma-hud`, explains the last time the status line could not be drawn, and
shows the command that fixes each problem. If the status line ever reads
`[Error] run: luma-hud doctor`, this is the command to run.

## Changing what it shows

**Ask Claude,** in your own words: "hide the 5 hour thing for now", "what
can this show?", "why is that amber?", "make it one line again". Said
"for now", a change is for this session; said "everywhere", for every
session; said neither, for this session, and Claude asks whether you want
it everywhere too. Claude says what it changed and how to undo it. Type
`/hud` to start the skill by name.

**Or name the setting yourself.** Everything works without settings. To
change something:

```sh
hud set model.effort.show never              no effort after the model
hud set usage.seven_day.show always          the seven-day window all the time
hud set git.disabled true                    no Git, and Git is never run
hud set project.folder_name.trailing_slash true   luma-hud/ main, a slash after the folder
hud set context.percent.color_when critical  red near compaction, never amber
hud set context.tokens.color_when none       tokens never colored
hud set layout.preferred_line_max 2          up to two lines, before anything shrinks
hud set layout.separator.default "·"         another separator
hud unset git.disabled                       back to the default
hud settings                                 every setting, and where each came from
```

**To see without changing:**

```sh
hud print                                    your status line, drawn here
hud print --labels                           with each item named under it
hud print --with context.percent.show=always what a change would look like
hud explain                                  why it looks as it does right now
hud segments                                 every item it could show
```

**For one session only,** add `--session <id>` to `set`, `unset` or
`settings`; Claude does this for you. A session's own changes last
through resume, until something is changed for every session; they are
removed once Claude Code no longer keeps the session.

**Views and presets.** A view is your settings saved under a name, to
come back to. A preset is a view built into Luma HUD: `balanced`, in
effect until you load another, `minimal` and `detailed`.

```sh
hud view list                                your views and the presets, the one in effect marked
hud view load minimal                        a view or a preset; --session for this session only
hud view save reviewing                      the settings in effect, as a view
hud view delete reviewing                    a view of yours
hud print --with view.active=minimal         how a view would look, changing nothing
```

- **A view never changes a global setting,** such as the separator, the
  color scheme or `layout.preferred_line_max`.
- **Changes on top of a view are unsaved** until `hud view save`;
  loading another view drops them and lists them, so you can put them
  back. `hud set view.unsaved_changes ask` makes loading ask first.
- **A preset you load is followed:** a later release that improves
  `balanced` improves your line. Saving your own `balanced`, with
  `--overwrite`, takes its place and stays as you saved it; the preset is
  always `preset:balanced`, and deleting yours brings it back.
- **A view may keep its own line max,** `layout.line_max`, so a view meant
  for two lines doesn't count against a one-line preference.
- **To see the view on the line,** `hud set meta.view.show always`: it
  shows `view: reviewing` on a line of its own, `*` once it has unsaved
  changes.

Each part of the line is a segment, such as `context.percent`, with the
same few settings:

- **`show`:** `never`, `always`, or `auto`, shown only while it is relevant.
- **`show_when`:** with `auto`, the conditions that show it, such as
  `wont_make_it` for the seven-day window. Each segment's design lists
  its conditions.
- **`color_when`:** `warn`, amber then red; `critical`, red only;
  `unknown`; or `none`. Showing and color are apart: color never makes a
  segment show.
- **A facet off,** such as `git.disabled true`, hides all of its segments
  and keeps their own settings for when it is back on.

A list takes its words apart, such as `hud set
usage.five_hour.color_when warn`. `hud settings --help` lists what each
setting is for. The next update shows a change.

**From v0.3:** v0.4 changes the settings, and does not carry v0.3's over.
An old key, such as `branch.cap`, is reported by `hud doctor` as unknown
and otherwise ignored; `hud settings` lists the new ones. Settings live in `~/.config/luma/luma-hud/config.toml`; you can
edit it by hand too, and `hud set` changes only the line it needs, keeping
your comments. A mistake in the file never blanks the status line: the
default is used, and `hud doctor` says what is wrong.

## When something looks wrong

If the status line shows something it should not, even for a moment, turn
on debug mode and keep working until it happens again:

```sh
luma-hud debug on
```

For the next hour (`--for 3h` for longer, `--until-off` until you stop
it), every update Claude Code sends is logged, with what the status line
drew from it. `luma-hud debug status` shows the last few; the log is in
`~/.local/state/luma/luma-hud/log/`, kept under 100 MB, or `log.max_size`. The log holds your
paths and project names, so read it before sharing it. `luma-hud debug off`
stops it early.

## Removing it

```sh
luma-hud uninstall
```

It removes the status line entry and puts back any it replaced, and the
`hud` skill and the permission it added. Then delete
`luma-hud` and `hud`: from `~/.local/bin` if the installer put them there,
or from Go's bin folder if you used `go install`.
