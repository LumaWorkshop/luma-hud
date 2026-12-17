# Luma HUD

![Luma HUD: a heads-up display for your AI agent](assets/brand/luma-hud-intro.png)

**A heads-up display for your AI agent.**

Your agent is spending context, money and your usage window while you work.
Luma HUD puts the few numbers that should change what you do next into one
quiet line at the bottom of Claude Code.

## What this is

> **Status: early.** v0.1 is in progress: the default slim view, for Claude
> Code. The design is in [docs/](docs/README.md).

Luma HUD is a status line for Claude Code: a small, fast program the harness
runs on every update. One line shows the model and its effort, a gauge of
context used, and your five-hour usage window, or the session's cost on an
API-key account. When you want more, expand it into full views of the
session, Git and context, then collapse it again.

## Why

Most status lines show too little to act on, or so much that you stop
reading them. Luma HUD shows only what changes a decision: when to compact,
when to slow down, when to hand work off. It renders what Claude Code
already reports instead of guessing, so the numbers are the harness's own,
and it stays out of the way until something needs your attention.

## Getting started

**Install** (needs Go 1.27 or later)

```sh
go install github.com/lumaworkshop/luma-hud/cmd/luma-hud@latest
luma-hud install     # points Claude Code's status line at Luma HUD
luma-hud doctor      # checks the setup
```

`luma-hud install` changes `~/.claude/settings.json`, naming `luma-hud`
by its path relative to your home folder, so no username is written; it
also prints the entry, to paste into a dotfiles manager's source if one
owns that file. `--project` or `--local` set it up for one project
instead. If you already have a status
line, it leaves it alone unless you say to replace it, and `luma-hud
uninstall` puts it back.

**Using Luma HUD**
- [Design principles](docs/design/design-principles.md): what Luma HUD is
  for, and how it decides what to show.
- [`slim.core`](docs/design/views/slim.core/mockup-v1.md): the default line,
  mocked up in every state.
- [Requirements](docs/requirements.md): what it promises to do.

**Working on Luma HUD**
- [Documents index](docs/README.md): every document and its job.
- [MVP roadmap](docs/design/mvp-roadmap.md): where we are and what is next.
- [Glossary](docs/glossary.md): the words we use, and the ones we don't.
- [Decision records](docs/decisions/README.md): what is settled, and why.
- [Policies](docs/policy/): the command line, Go, and where configuration
  lives.
- [Views](docs/design/views/README.md): how a view is mocked up before it is
  built.

## License

[Apache 2.0](LICENSE).
