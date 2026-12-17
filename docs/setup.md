# Setting up Luma HUD

How to install Luma HUD and show it in Claude Code's status line. To work on
Luma HUD itself, see [maintainers.md](maintainers.md) instead.

## What you need

- **[Claude Code](https://code.claude.com).**
- **[Go](https://go.dev/dl/) 1.27 or later,** to install Luma HUD. A package
  comes later.

## 1. Install luma-hud

```sh
go install github.com/lumaworkshop/luma-hud/cmd/luma-hud@latest
```

This puts `luma-hud` in Go's bin folder: `$(go env GOBIN)` if you have set
it, otherwise `$(go env GOPATH)/bin`. Check it's on your `PATH`:

```sh
luma-hud --version
```

If it is not found, add that folder to your `PATH` in your shell's profile.

## 2. Add the hud shortcut

`hud` is the short name to type (ADR-0005). Until a package creates it, make
it yourself, next to `luma-hud`:

```sh
ln -s luma-hud "$(dirname "$(command -v luma-hud)")/hud"
```

## 3. Show it in Claude Code

```sh
luma-hud install
```

This sets Claude Code's status line in `~/.claude/settings.json`, keeping
every other setting as it was.

- **It names `luma-hud` by its path relative to your home folder**, such as
  `$HOME/go/bin/luma-hud render`, so it works whatever Claude Code's `PATH` is,
  and no username is written into the file.
- **If `luma-hud` is ever missing**, on another machine or after removing
  it, the status line says `luma-hud not installed:` and where to get it,
  instead of going blank.
- **If you already have a status line**, it leaves it alone and shows the
  command that replaces it, `luma-hud install --replace`, which keeps a copy
  for `luma-hud uninstall` to put back.
- **For one project instead**: `--project` writes the project's shared
  `.claude/settings.json`, and `--local` its `.claude/settings.local.json`,
  just for you. Teammates without Luma HUD see where to get it.

**If a dotfiles manager owns `~/.claude/settings.json`**, such as one that
generates it from a template, it may put your old status line back the next
time it runs. Add the entry to its source instead. `luma-hud install` prints
the entry, ready to paste:

```json
"statusLine": {
  "type": "command",
  "command": "$HOME/go/bin/luma-hud render 2>/dev/null || echo 'luma-hud not installed: github.com/LumaWorkshop/luma-hud'"
}
```

## 4. Check it

```sh
hud doctor
```

It checks the status line Claude Code will use and that it can run
`luma-hud`, explains the last time the status line could not be drawn, and
shows the command that fixes each problem. If the status line ever reads
`[Error] run: luma-hud doctor`, this is the command to run.

## Removing it

```sh
luma-hud uninstall
```

It removes the status line entry and puts back any it replaced. Then delete
`luma-hud` and `hud` from Go's bin folder.
