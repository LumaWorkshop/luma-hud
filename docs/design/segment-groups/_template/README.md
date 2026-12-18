# `example.group` segment group

One sentence: what this segment group shows, and the decision it informs.

| | |
|---|---|
| Kind | Segment group (ADR-0018, ADR-0020) |
| Facets | The facet of each of its segments, such as Git |
| Mockup | [mockup.md](mockup.md), v1 |
| Status | `draft` |
| Implemented | No |

The segment group's name follows `group.facet.group_name` or
`group.group_name`, whichever P38 settles; the folder is named for the
segment group without its `group.` prefix, such as `git.branch/`.

## Problems it solves

<!--
The questions a person has that this segment group answers, in their
words. Each should trace to a segment in the mockup, and each segment to
one of these. Mark inferred problems (proposed).
-->

- Problem.

## Goals

<!--
What the segment group must achieve to have done its job, including the
rules it always keeps, stated positively. Cite requirements where they
apply. Mark inferred goals (proposed); unmarked ones the maintainer stated.
-->

- Goal.

## Non-goals

<!--
What the segment group deliberately does not attempt, however tempting,
and why. A mockup that reaches for one of these has drifted.
-->

- Non-goal.

## Files

- [mockup.md](mockup.md): the standard look, every variant, the logic.
- [CHANGELOG.md](CHANGELOG.md): each version, what changed and why.
- [research.md](research.md): what was weighed for this segment group
  alone, and the catalog rows it considered.
