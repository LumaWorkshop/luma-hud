---
type: design
group: group.example
version: 1
status: draft
implemented: no
date: YYYY-MM-DD
---

<!--
Copy the _template folder to a folder named for the segment group, such as
git_overview/. A later version is an edit to this file: raise version, set
status back to draft, and say what changed and why in CHANGELOG.md,
naming the commit that holds the version before. Fill every section; one
with nothing real in it says "None". Delete these comments. What belongs
in this file, and what never does, is ADR-0020's *What goes where*; the six
requirements a design meets are in ADR-0020 too. Terms are the glossary's.
No em-dashes. Short sentences. The examples below are placeholders, not a
design.
-->

# `group.example`

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## Standard look

<!--
The typical state, plain, exactly as printed: the segment group alone.
Whole composites belong to presets, in docs/design/presets/. Where a join
rule names a neighbor, such as no_separator_after, show that neighbor and
no other, so the join can be seen.
-->

```
5h 37%
```

## Variants

<!--
Every variant that looks different: one per kind, not one per value. A
new variant is needed only when the text, the shape or the style changes.
The kinds to consider, where they apply:

- calm: nothing relevant, so what shows by default and what hides;
- each condition that turns a segment on;
- warn and critical;
- unknown values, and before the harness has reported them;
- long values, and how the segment group shrinks;
- falling to the next line, and backfilling;
- the longest likely.

Each entry: a bold name, the segment group alone (with a neighbor only
where a join rule names it), then a sentence or two saying when it happens, which
segments show and why, and what is styled. Together they show every
condition, style rule, join rule and shrink in the Logic section at least
once. Each becomes a test once code exists.
-->

**Off pace**

```
5h 61%
```

61% used with 40% of the window gone, so the condition *off pace* is true
and `example.percent` is `critical`. `example.label` stays plain.

## Explainer

<!--
Why this segment group looks like this. What decision each segment
informs, after the information value test in the design principles. Why
these segments share a segment group, and why in this order. What was left
out, and why. Plain words, for someone who has never seen it.
-->

## Logic

<!--
Stated once, precisely enough to implement and test. Conditions are short
expressions over normalized snapshot fields, collected values and setting
paths. Where several style rules match, the later one wins.
-->

**Segments**

<!--
Every segment of this segment group, in order. Default is the curated
choice, never, always or auto, or Required. Hides when it doesn't
apply: when the segment returns empty text, whatever its choice, because
its value has no meaning here. When unknown: whether the segment hides or
shows as unknown when its value should be there but can't be read, and
why; hidden when nothing is lost, shown when hiding would hide a problem
or make the composite blink or jump (R6).
-->

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `example.label` | Example | "5h" | Auto | `five_hour is absent`: an API-key account | Hides, with `example.percent` |
| `example.percent` | Example | "37%" | Auto | `five_hour is absent`: an API-key account | Hides: nothing is lost before the first response |

**Conditions**

<!--
The curated conditions of each segment, two to four at most, joined by
or. A segment with one obvious condition has one row, and no checkboxes.
Tag: warn, critical or situational. A condition's number is a setting,
listed under Settings read.
-->

| Segment | Condition | Name | Tag | Ticked by default | True when |
|---|---|---|---|---|---|
| `example.percent` | Off pace | `off_pace` | critical | Yes | `five_hour.used - five_hour.elapsed > example.critical_margin` |

**Style rules**

| Segment | Class | Emphasis | When |
|---|---|---|---|
| `example.percent` | `critical` | | Off pace is true |

**Join rules**

<!--
What goes between each pair of neighboring segments: a space, the
separator, or nothing; and when, if it depends on which neighbors show.
-->

| Between | Joined by | When |
|---|---|---|
| `example.label`, `example.percent` | A space | Always |

**Placement**

<!--
Where this segment group sits in the priority order. no_separator_after:
the segment groups it joins by a space, not the separator, when it follows
one of them on the same line, because the two read as one phrase (P40).
Backfill: enabled, it may move up to fill a gap on an earlier line;
disabled, it keeps its place in order. Set by Luma HUD, with the reason.
-->

| | |
|---|---|
| Priority | After `group.before`, before `group.after` |
| `no_separator_after` | None: the separator before it, after any segment group |
| Backfill | Enabled: it reads alone, so moving up loses nothing |

A segment group takes no settings about what shows or how it looks; a
person controls those through its segments. Where it sits on the lines is
layout, which can be moved (P41).

**Shrinking**

<!--
For each segment that supports shrinking: its smallest width, how it
shrinks so what matters survives, and in what order. Or "Does not shrink",
with the reason.
-->

Does not shrink: at most 7 columns.

**Settings read**

| Setting | Default |
|---|---|
| `example.critical_margin` | 5 points |

**Width**

<!-- Columns for the segment group alone in the standard look and each variant. -->

| Variant | Columns |
|---|---|
| Standard look | 6 |

## Open questions

<!-- What this version does not settle. -->

None.
