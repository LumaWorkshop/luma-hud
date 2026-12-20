# How to show things

Templates, one per kind. Reach for them first: two runs of the same
ordinary menu usually look the same. They are tools, not rules: when a
better way to show something fits what the person wants, use it.

Every line you print looks as it would in the status line. Keep dressing
light: nothing that pushes a line to wrap or parts a number from its line,
and nothing so bare that it reads as a list of strings. When a line would
wrap, draw it with shorter sample values, such as a shorter branch, and say
you did.

## A change made

```
Hid the five-hour usage window, in this session.
  usage.five_hour.show = never   (was always)

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | luma-hud main

Want it hidden in every session too? "Undo that" puts it back.
```

## Line options, a few

Each option a whole line, numbered, with the number set apart so each line
stands alone. An arrow marks what they asked for; your recommendation goes
in plain text under the choices.

```
A few ways, each as your line would look:

  1  Opus 4.5 (high) ▓▓▓░░░░░ 42% | 5h 37% | luma-hud main
     the percent instead of the tokens
→ 2  Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | luma-hud main
     the percent beside the tokens
  3  Opus 4.5 (high) 42% | 5h 37% | luma-hud main
     the percent alone, no gauge

I'd go with 1: one number, and the gauge already shows how full it is.
Which one?
```

## Line options, many

Grouped by facet, each with what it adds. Long lines shortened to the part
that changes, with … for the rest.

```
Things you could add, each as your line would look:

Context
  1  … ▓▓▓░░░░░ 42% 168K/400K | …
     the percent

Git
  2  … | luma-hud git:main
     a label before the branch
  3  … | luma-hud main* ⇣1⇡2
     behind and ahead colored too, not only the arrows

Say a number, or tell me what you're after.
```

## Color options

The chat shows no color, so the line once, the ways under it, never the
same line twice pretending each is colored.

```
Opus 4.5 (high) ▓▓▓▓▓▓░░ 340K/400K | 5h 37% | luma-hud main

Ways to color it as it fills:
  1  the tokens red, close to compaction (as now)
  2  the gauge red too
  3  the gauge amber, then red, like the tokens

I'd go with 1: the same warning, with less color. Want to try one? I'll
show it in your status line for this session, and you can keep it or put
it back. Or see 2 in color first, by typing:

! luma-hud print --session ${CLAUDE_SESSION_ID} --with context.gauge.color_when=critical --given context.tokens=360K --force-color
```

## The anatomy

Drawn by `print --labels`, never by hand. Shown as it comes, then the
offer.

```
Here's your status line, with each item named:

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main
^^^^^^^^ ^^^^^^ ^^^^^^^^ ^^^^ ^^^^   ^^ ^^^   ^^^^^^^^ ^^^^
│        │      │        │    │      │  │     │        └ branch
│        │      │        │    │      │  │     └ project folder
│        │      │        │    │      │  └ five-hour usage
│        │      │        │    │      └ five-hour label
│        │      │        │    └ where Claude Code compacts
│        │      │        └ context used
│        │      └ context gauge
│        └ effort
└ model

Would you like to add something, change how something looks, or remove
something?
```

## A demonstration

Showing what an item does, not a choice: their own line, drawn by `print
--given` with the data that makes the situation.

```
Here's how a long branch shortens, on your own line:

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud …PROJ-1234…session-expiry

It keeps the ticket key whole, then the end, which tells parallel branches
apart.
```

## Past the preferred line max

```
I've applied it in this session. It now takes two lines:

Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37%
luma-hud git:main* ⇣1⇡2

Your status line is set to use one line. You can:
  1  keep it, and make two lines the setting
  2  keep it just here, as an exception
  3  put it back
```

## Pushing back

Why the item is there, the line without it, and the question. Once.

```
Right now context is critical (red): Claude Code will compact this session
in about 27K tokens. That's the color that gives you time to wrap up and
save notes before it compacts.

Without it, your status line would be:

Opus 4.5 (high) | 5h 37% | luma-hud main

Are you sure you want to hide it?
```

## An explanation

The story first, the numbers second, an offer when one fits. No limit on
length; said like a person explaining a design they care about.

```
That's the context you've used, and it's warning (amber) because compaction
is getting close. The idea is to give you a heads-up while there's still
room to finish what you're doing; red comes later, when it's time to wrap
up and save notes before Claude Code compacts. Until then it stays plain,
so it only catches your eye when it matters.

Right now: 340K used, compaction at about 367K. Amber starts 100K before
that, red 40K before.
```

## Views and presets

Listed together, presets marked, the one in effect marked, each drawn as
it would look when the person wants to see them, by `print --with
view.active=<name>`.

```
Your views, and the presets:

  1  reviewing   ← in effect
     Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% 7d 20% | luma-hud main
  2  balanced (preset)
     Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main
  3  minimal (preset)
     Opus 4.5 (high) 42% | main

Say a number to load one, for now or everywhere.
```

## Saving a view

```
Want to keep this as a view? A view is your settings saved under a name, so
you can come back to them. You're on reviewing:

  1  save it to reviewing
  2  save it as a new view: give me a name
```
