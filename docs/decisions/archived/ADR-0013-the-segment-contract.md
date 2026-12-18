---
type: decision
title: The segment contract - data in, segment parts out
decided: 2026-12-17
stage: archived
archived: 2026-12-18
archived_reason: Segments no longer return segment parts; each returns styled text, and layout moved to segment groups, through the pivot proposal.
superseded_by: ADR-0019
reopen_trigger: A segment needs to fetch for itself, to know its neighbors or the line's width, or a segment part needs more than one style class.
---

# ADR-0013: The segment contract: data in, segment parts out

**Archived 2026-12-18, superseded by
[ADR-0019](../ADR-0019-the-segment-contract-data-in-styled-text-out.md).**
Kept as the record of what was decided and why.

## Summary

A segment is like a React component, highly simplified. It is handed the
normalized snapshot, the collected values it needs and the settings about
its value, and it returns segment parts: named pieces of text, each with at
most one style class and an emphasis. It never fetches anything. Everything
else, from turning segments on and off to color and joining, is the
renderer's.

Turned into a record from
[research-segment.md](../../design/research-segment.md), where each point was
agreed with the maintainer on 2026-12-17.

## Problem

Every segment in every release is written to this contract, so it is the
code most often copied and the costliest to change. The release plan names
it the first seam v0.1 must build, so that later releases add segments
rather than reshape them. An earlier attempt, ADR-0010, was withdrawn
unreviewed because it fixed rules before they were understood: one style
per segment, four fixed styles, no say over width. This record holds only
what has since been agreed.

## Decision

**What a segment is given**

- The normalized snapshot (ADR-0009).
- The collected values it declares it needs, gathered by the renderer
  first. The current time is one. Values derived from collected data, such
  as the five-hour pace, are computed outside the segment and handed in.
- The settings about its value, such as a threshold table, keyed by part
  path. Never settings about whether it or its parts are on.

**What a segment does**

- **Decorates, never fetches.** It reads no files, runs no commands and
  checks no clock. Given the same inputs it returns the same output, so a
  saved harness snapshot and a fixed time are all a test needs.
- **Knows nothing of other segments**, nor of the line's width.

**What a segment returns: segment parts**

Each segment part has:

| Field | Meaning |
|---|---|
| Name | Its name within the segment, such as `effort`. With the segment's name it forms the part path, `model.effort`, which is also the settings key for it. |
| Text | What it shows, with its own decoration: the parentheses of `(high)` belong to `effort` and vanish with it. Plain text: never escape codes. |
| Style class | At most one, or none. Named for an outcome, never an element: `warn`, `critical`, `error`. `critical` is a threshold that says act now; `error` is something gone wrong (amended 2026-12-18). Never combined. |
| Emphasis | Dim, normal or strong; normal when not given. |
| Kind | Text, the default; or a gauge, which the renderer draws from props: `Percent`, required, and `Cells`, optional. |
| Value | Marks the part that is the segment's value, such as its percent. How far a segment's style class reaches, the value alone or every part, is the renderer's, from a setting. |
| Cut | Optional, for text that can grow: a maximum width, a minimum below which the segment hides, and a cut style (the end, the middle, or the middle keeping a Jira-style key). The renderer does the cutting. |
| Attach | Draws the part right after the one before it, with no space: the `*` in `main*`. Added 2026-12-17 for branch. |
| Optional | Dropped first when the line is short of room, before a part is cut: `(detached)`. Added 2026-12-17 for branch. |

A sketch, not code to copy:

```go
{Name: "name",   Text: "Opus 4.5"}
{Name: "effort", Text: "(max)", Class: "warn"}
{Name: "gauge",  Gauge: Gauge{Percent: 93, Cells: 8}, Class: "error", Emphasis: Strong}
{Name: "name",     Text: branch, Cut: Cut{Max: 50, Min: 8, Style: MiddleKeepKey}}
{Name: "dirty",    Text: "*", Attach: true}
{Name: "detached", Text: "(detached)", Optional: true}
```

- **A segment may set a default class and emphasis**; a segment part with
  none takes the segment's. It replaces, never merges.
- **Returning no segment parts hides the segment.** A segment part with
  empty text is hidden. An unknown value hides its segment part, or its
  segment, rather than being guessed.
- **A segment declares how a segment part may be cut; the renderer cuts
  it.** The segment gives the full text, a maximum width from its
  setting, and a cut style, as it gives a gauge's props. It never cuts its
  own text. This keeps cut rules in one place, tested once, and leaves the
  renderer free to tighten a cap when the line is short, rather than only
  dropping whole segments. It does, from v0.2: see *What the renderer
  does*. How the rest of the line shortens is left to the harness (R2).

**What the renderer does**

- **Calls only the segments that are on**, and drops the segment parts
  that are off. A segment always returns all its segment parts.
- **Maps style classes and emphasis to a color scheme**, or to nothing
  under `NO_COLOR`. A style class the scheme does not define renders plain.
- **Strips control characters from every segment part's text**, so text
  from outside, such as a branch name, cannot recolor or hide the line.
  Since segments never emit escape codes, nothing legitimate is lost.
  Agreed with the maintainer, to revisit if stripping ever removes
  something legitimate.
- **Recovers from a segment that crashes**: hides it, logs the reason in
  the state directory, and renders the rest.
- **Cuts segment parts** to their declared maximum width in their declared
  style, or tighter to fit the line: a part that may be cut gets the room
  the line has left, the terminal's width from the harness (`COLUMNS`)
  less the harness's margin and everything drawn before it. Optional parts
  go first, then the part is cut, and with less room than its minimum the
  segment hides. Without a width it keeps its maximum. Agreed 2026-12-17
  for branch (R2, `slim.core` v5); a segment still never knows the width.
- **Joins segments** into the view's view layout of segment groups.

**Not decided here**

- How the whole line shortens when it does not fit; open in
  research-segment.md.
- Which style classes exist beyond `warn`, `critical` and `error`, and the vocabulary
  a color scheme uses to describe their look.
- Whether every segment uses the same few setting keys.
- Code shape: a struct or an interface, left to the implementer.

## Why

- **Color in one place.** Segments name outcomes; the color scheme decides
  how they look. Color schemes, `NO_COLOR` and light or dark backgrounds
  change one table, not every segment.
- **Pure segments are testable** from fixtures alone, and each mockup
  variant becomes a test (ADR-0011).
- **Collection by the renderer** puts every slow or failing source under
  one deadline (R8), and keeps Git, the clock and later sources out of
  segment code.
- **Segment parts** let one piece of a segment be styled, hidden, turned
  off or cut without the others, which every view so far has needed.
- **Inheritance and one class per part** keep the common case short: most
  segment parts name nothing.
- **Stripping control characters** closes a real hole: a branch name can
  carry escape codes.

## Alternatives

- **Segments return colored strings**, as most status lines do. Rejected:
  every segment would handle color schemes and `NO_COLOR`, and could not be
  styled per part.
- **ADR-0010's shape**: one style per segment, four fixed styles, no
  width. Withdrawn: each limit was a rule made too early.
- **Combined classes**, as in CSS. Rejected: order-dependent merges; bold
  and dim are emphasis, not outcomes.
- **Segments fetch lazily for themselves.** Rejected: no shared deadline,
  and impure.
- **Segments cut their own text**, with a shared helper. The first form of
  this record. Rejected: the text reaches the renderer final, so the line
  could only shorten by dropping whole segment parts or segments.
- **Marking only some text untrusted**, as Starship does. Rejected for
  stripping every part: simpler, and nothing is lost.

## Tradeoffs

**Cons**
- A segment needing a value computed from collected data waits for a
  producer outside it, one more piece to write.
- One style class per segment part means a genuinely new combination of
  outcomes needs a new style class.

## Revisit When

A segment needs to fetch for itself, to know its neighbors or the line's
width, or a segment part needs more than one style class; or stripping
control characters from every segment part removes something legitimate.

## References

- [research-segment.md](../../design/research-segment.md): every point here,
  with the alternatives weighed and the dead ends.
- [release-plan.md](../../design/release-plan.md), *Building without cutting
  corners*.
- ADR-0008, ADR-0009, ADR-0011.
- [glossary](../../glossary.md): *Segment*, *Segment part*, *Part path*,
  *Style class*, *Color scheme*, *Untrusted text*.
