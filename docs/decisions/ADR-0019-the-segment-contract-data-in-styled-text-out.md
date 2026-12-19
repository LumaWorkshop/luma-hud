---
type: decision
title: The segment contract - data in, styled text out
decided: 2026-12-18
stage: draft
supersedes: ADR-0013
reopen_trigger: A segment needs to fetch for itself, to know its neighbors or the line's width, or more than one style class; or a piece of content cannot be told as one segment.
---

# ADR-0019: The segment contract: data in, styled text out

## Summary

A segment is like a React component, highly simplified, and now without
parts. It is handed the normalized snapshot, the collected values it needs
and the settings about its value. It returns styled text: one string to
draw, or a gauge the renderer draws, with at most one style class and an
emphasis; which of its conditions are true now; and, if it supports
shrinking, how. Returning no text hides it. It returns no layout: where it
goes, what sits beside it and which line it lands on are its segment
group's and the renderer's. It belongs to one facet, is named
`facet.segment_name`, and never fetches anything.

A sketch of what `model.effort` returns, not code to copy:

```go
{
    Text:       "(max)",      // or a gauge: Gauge{Percent: 42, Cells: 8}
    Class:      "warn",       // at most one style class
    Emphasis:   Normal,
    Conditions: []string{"max"},  // which of its conditions are true now
    Shrink:     nil,          // or how it may shrink, if it supports it
}
```

Supersedes ADR-0013, whose segments returned segment parts. What ADR-0013
decided about purity, collection, style classes and untrusted text carries
over unchanged. Agreed with the maintainer on 2026-12-18, through
[mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md).

## Problem

ADR-0013's segments returned segment parts, so that one piece of a segment
could be styled, hidden, turned off or cut alone. With each segment now
shown never, always or when relevant (ADR-0017), every part would need that
choice too, and the settings would have to say "a segment or a segment part"
everywhere. Parts also carried layout, attaching, separating and dropping
first, that belongs with the segment groups that now own layout (ADR-0018).

## Decision

**A segment draws one thing**

- **One string of styled text, or one gauge.** There are no segment parts:
  what was a part is its own segment:
  `model.name`, `model.effort`, `context.gauge`, `context.percent`,
  `git.branch`, `git.dirty`.
- **It is named `facet.segment_name`,** which is also its settings key, and
  belongs to exactly one facet.
- **It may be required:** always shown, outside never, always and relevant.
  For now, only the model's name.

**What a segment is given**

- The normalized snapshot (ADR-0009).
- The collected values it declares it needs, gathered by the renderer first
  (ADR-0015). Values derived from collected data, such as the five-hour pace,
  are computed outside it and handed in.
- The settings about its value, such as a condition's number. Never whether
  it is shown.

**What a segment does**

- **Decorates, never fetches.** It reads no files, runs no commands and checks
  no clock. Given the same inputs it returns the same output, so a saved
  harness snapshot and a fixed time are all a test needs.
- **Is given, never looks:** among its inputs, the renderer passes which
  segments of its own segment group are shown, as a component is handed
  state rather than reading its siblings. A segment never inspects another
  segment, never sees another's value, and knows nothing of the line's
  width. Needed by `color_unless_shown` and by `context.window` hiding
  with tokens; amended with the maintainer on 2026-12-18.

**What a segment returns**

| Field | Meaning |
|---|---|
| Text | What it shows, with its own decoration: the parentheses of `(high)` belong to `model.effort` and vanish with it. Plain text, never escape codes. Empty hides the segment. |
| Style class | At most one, or none: `warn`, `critical`, `error`, `unknown`, `added`, `removed` (glossary). Never combined. |
| Emphasis | Dim, normal or strong; normal when not given. |
| Kind | Text, the default; or a gauge, which the renderer draws from props: `Percent`, required, and `Cells`, optional. |
| Conditions | Which of its curated conditions are true now, by name. The renderer combines them with the person's ticked conditions, joined by *or*. |
| Shrink | Optional, for a segment that supports shrinking: its smallest width, and how it shrinks, such as the branch's middle cut keeping a Jira-style key. The renderer does the shrinking, and only once falling to the next line would pass the preferred line max (ADR-0017). |

- **Each segment declares its conditions:** a name, a description, a tag,
  warn, critical or situational, and any number it takes, with a default.
  Curated by Luma HUD; a person ticks them, never writes them.
- **An unknown value hides the segment,** or shows it as unknown, rather than
  being guessed: decided per segment, in its mockup (R6).

**What moved to segment groups** (ADR-0018)

- Attaching with no space, as the `*` in `main*`; separators between
  segments; which segment drops or shrinks first.

**What the renderer does**

- **Decides which segments show:** required ones always; otherwise by the
  person's choice, never, always or relevant, and for relevant, by the
  segment's true conditions against the ticked ones. A segment not shown is
  never called, so a turned-off Git segment runs no Git.
- **Maps style classes and emphasis to the color scheme,** or to nothing under
  no-color or `NO_COLOR`.
- **Strips control characters from every segment's text,** so text from
  outside, such as a branch name, cannot recolor or hide the composite.
- **Recovers from a segment that crashes:** hides it, logs the reason, and
  renders the rest.
- **Places segments by their segment groups,** in priority order, and fits
  them (ADR-0017, ADR-0018).

**Not decided here**

- Which style classes exist beyond those six.
- Whether color reaching the whole segment group, not only one segment,
  remains a choice (proposal, P10).
- Each segment's conditions and shrinking, decided in its mockup.
- Code shape: a struct or an interface, left to the implementer.

## Why

- **One piece per segment** gives every setting one shape: each segment shows
  never, always or when relevant, with no "segment or segment part".
- **Layout in segment groups** keeps a segment ignorant of its neighbors, as
  ADR-0013 already wanted.
- **Conditions reported by the segment, combined by the renderer,** keep the
  segment pure and the person's choices out of it.
- **Carried over from ADR-0013:** color in one place, pure segments testable
  from fixtures, collection under one deadline, and stripping control
  characters, which closes a real hole.

## Alternatives

- **Segment parts,** ADR-0013. Superseded: see *Problem*.
- **An umbrella word, *item*, for a segment or a part.** Rejected: vague, and
  unneeded once there are no parts.
- **Segments deciding their own visibility.** Rejected: it would put the
  person's choices inside the segment.
- **Segments returning colored strings.** Rejected, as in ADR-0013: every
  segment would handle color schemes.

## Tradeoffs

**Cons**
- More segments: what was one segment with three parts is three segments and
  a segment group.
- A style level computed once, such as context's warn, now feeds several
  segments, each asking for it.

## Revisit When

A segment needs to fetch for itself, to know its neighbors or the line's
width, or more than one style class; or a piece of content cannot be told as
one segment.

## References

- [mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md),
  [research-segment.md](../design/research-segment.md).
- ADR-0009, ADR-0011, ADR-0015, ADR-0017, ADR-0018.
- Requirements R37 to R41.
