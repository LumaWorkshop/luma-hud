---
type: design
preset: example
version: 1
status: draft
implemented: no
date: YYYY-MM-DD
---

<!--
Copy the _template folder to a folder named for the preset, such as
balanced/. A later version is an edit to this file: raise version, set
status back to draft, and say what changed and why in CHANGELOG.md,
naming the commit that holds the version before. A preset is its
definition and one mockup, nothing more (ADR-0020): no variants and no
explanation of how a segment works, which its segment group's design
says. Fill every section; one with nothing real in it says "None". Delete
these comments. No em-dashes. Short sentences.
-->

# `example` preset

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## At rest

<!--
The one mockup: the whole composite on an ordinary session with nothing
to act on, exactly as printed, at 80 columns. Say what the session is:
the model, context used, the account, the branch.
-->

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37% | main
```

A session on Opus 4.5 at high effort, 168K of a 400K auto-compact window,
a subscription on pace, on `main` with a clean tree.

## Definition

<!--
Every segment, in the composite's order, with what this preset sets: its
show, the conditions ticked when it is auto, and its color_when. Name each
segment group's design. A facet the preset turns off says so.
-->

**Facets off:** none.

| Segment | Show | Conditions ticked | Color when | Segment group |
|---|---|---|---|---|
| `model.name` | Required | | `[]` | [group.model](../../segment-groups/model/design.md) |

**Left as they are:** every other setting, such as the thresholds, the
separator and the preferred line max.

## Open questions

None.
