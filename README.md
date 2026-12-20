# Luma HUD

![Luma HUD: a heads-up display for your AI agent](assets/brand/luma-hud-intro.png)

**A heads-up display for your AI agent.**

Your agent is spending context, money and your usage window while you work.
Luma HUD puts the few numbers that should change what you do next into one
quiet line at the bottom of Claude Code.

## What this is

> **Status: early.** v0.6.0: views and presets, for Claude Code. The
> design is in [docs/](docs/README.md).

Luma HUD is a status line for Claude Code: a small, fast program the harness
runs on every update.

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main* ⇣1⇡2
```

One line shows the model and its effort; context used, as a gauge and
tokens of the window where Claude Code compacts; your five-hour
usage window, or the session's cost on an API-key account; and the
project's folder and its branch, with its changes and how far it is from
upstream. Each item shows always,
never, or only while it matters, and color comes only when something needs
acting on. When there is more than one line holds, it can take a second,
if you allow it.

**Change it by asking Claude,** in your own words: "hide the 5 hour
thing for now", "why is that amber?", "put Git on its own line". The
`hud` skill, installed with Luma HUD, shows you your line with each item
named, makes the change for this session or every session, and says how
to undo it. Type `/hud` to start it by name.

**Save what you like as a view,** and come back to it by name, or start
from a preset: minimal, balanced or detailed. `hud view list` shows them
all.

## Why

Most status lines show too little to act on, or so much that you stop
reading them. Luma HUD shows only what changes a decision: when to compact,
when to slow down, when to hand work off. It renders what Claude Code
already reports instead of guessing, so the numbers are the harness's own,
and it stays out of the way until something needs your attention.

## Watch a demo

https://github.com/user-attachments/assets/dd5a2a07-1695-4de0-a7ce-9db9cca0a6ca

## Getting started

**Using Luma HUD**
- [Setup](docs/setup.md): install it and show it in Claude Code's status
  line.
- Already have the program? Add only the skill from Claude Code:
  `/plugin marketplace add LumaWorkshop/luma-hud`, then
  `/plugin install luma-hud@lumaworkshop`.
- [Design principles](docs/design/design-principles.md): what Luma HUD is
  for, and how it decides what to show.
- [Segment groups](docs/design/segment-groups/): each part of the line,
  mocked up in every state: model, context, usage, cost and Git.
- [Requirements](docs/requirements.md): what it promises to do.

**Working on Luma HUD**
- [For maintainers](docs/maintainers.md): run your clone's build, check a
  change, and work on the project.
- [Documents index](docs/README.md): every document and its job.
- [MVP roadmap](docs/design/mvp-roadmap.md): where we are and what is next.
- [Glossary](docs/glossary.md): the words we use, and the ones we don't.
- [Decision records](docs/decisions/README.md): what is settled, and why.
- [Policies](docs/policy/): the command line, Go, and where configuration
  lives.
- [The segment group template](docs/design/segment-groups/_template/): how
  a part of the line is designed and mocked up before it is built.

## License

[Apache 2.0](LICENSE).
