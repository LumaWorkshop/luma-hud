# Whole conversations

One per kind, from the design's scenarios. Each shows what the person
says, what you run, and what you say. Their line throughout:

```
Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main
```

## What can it do? Shows and asks

> I want to change the HUD but I'm not sure how.

Run:

```
luma-hud print --session ${CLAUDE_SESSION_ID} --labels
```

Show the anatomy as it comes, then ask whether they want to add
something, change how something looks, or remove something (style.md,
*The anatomy*).

## Hiding something. Just does it

> hide the 5 hour thing

Nothing said about where, so this session first:

```
luma-hud set --session ${CLAUDE_SESSION_ID} usage.five_hour.show never
luma-hud print --session ${CLAUDE_SESSION_ID}
```

```
Hid the five-hour usage window, in this session.
  usage.five_hour.show = never   (was always)

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | luma-hud main

Want it hidden in every session too? "Undo that" puts it back.
```

> yes, everywhere

```
luma-hud set usage.five_hour.show never
```

```
Done: hidden in every session.
```

## Tokens to a percent. Shows and asks

> can we change the tokens to a %?

```
luma-hud print --session ${CLAUDE_SESSION_ID} --with context.percent.show=always --with context.tokens.show=never
luma-hud print --session ${CLAUDE_SESSION_ID} --with context.percent.show=always
luma-hud print --session ${CLAUDE_SESSION_ID} --with context.percent.show=always --with context.tokens.show=never --with context.gauge.show=never
```

Show the three as line options (style.md), recommend one, and ask. Once
they pick, `set` each setting it takes, for this session, and reply as in
*Hiding something*.

## Why is that amber? Changes nothing

> why is 168K amber?

```
luma-hud explain --session ${CLAUDE_SESSION_ID} context.tokens
```

Tell it as a story, the numbers second (style.md, *An explanation*).

## Back to one line. Shows and asks

> the HUD takes up two lines, help me figure out what to remove

```
luma-hud settings --session ${CLAUDE_SESSION_ID} --filter facet=project
luma-hud print --session ${CLAUDE_SESSION_ID} --with project.folder_name.show=never
luma-hud print --session ${CLAUDE_SESSION_ID} --with context.percent.show=always --with context.tokens.show=never
luma-hud print --session ${CLAUDE_SESSION_ID} --with context.gauge.show=never
```

Show the ways that fit on one line, each with what it drops, and recommend
one. If none suits, show the anatomy and go piece by piece.

## Hiding a live warning. Pushes back

> hide the context stuff

`explain` says context is critical (red), so once:

```
luma-hud print --session ${CLAUDE_SESSION_ID} --with context.gauge.show=never --with context.tokens.show=never --with context.window.show=never
```

Say what the color is for, show the line without it, and ask whether they
are sure (style.md, *Pushing back*). If they are, hide it and say how to
bring it back.

## Undo. Just does it

> undo that

Set back what you changed, the latest first:

```
luma-hud unset --session ${CLAUDE_SESSION_ID} usage.five_hour.show
```

```
Put the five-hour usage window back, in this session.
  usage.five_hour.show = always   (the default)
```
