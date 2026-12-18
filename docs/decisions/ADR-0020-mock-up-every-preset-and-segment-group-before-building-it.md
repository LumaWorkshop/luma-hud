---
type: decision
title: Mock up every preset and segment group before building it
decided: 2026-12-18
stage: draft
supersedes: ADR-0011
reopen_trigger: Mockups stop matching what the code prints, a fact about a segment group has to be written in more than one place, or the templates cost more than the designs they describe.
---

# ADR-0020: Mock up every preset and segment group before building it

## Summary

Nothing that shows in the composite is built without a mockup. A **segment
group** mockup states how its segments work, once, in every variant. A
**preset** is defined, by its choices, and has one mockup: a single picture
of its composite at rest, with nothing explained, since how each piece works
is its segment groups'. The code implements the accepted mockups, and each
variant becomes a test.

Supersedes ADR-0011, which mocked up views, now replaced by presets and saved
settings (ADR-0017, ADR-0018). What ADR-0011 decided about mocking up first,
one folder per design, the six requirements of a mockup and acceptance by
the maintainer carries over. Agreed with the maintainer on 2026-12-18.

## Problem

ADR-0011 gave each view a folder and a mockup. Views are now saved settings,
which have nothing to mock up, while what needs designing before code has
split in two: what a person sees, which presets ship as whole composites, and
how each piece works, which segment groups own: their segments, conditions,
join rules and shrinking. Writing the second inside the first would repeat a
segment's design in every preset that shows it.

## Decision

- **Nothing that shows in the composite is built without a mockup,** and the
  code implements the mockup's `accepted` version.
- **A preset is defined, and has one mockup,** in
  `docs/design/presets/<preset>/`, such as `presets/balanced/`: its
  definition, each segment's choice and the conditions ticked; and one
  mockup, its composite at rest, so it can be seen. No variants and no
  explanation: it links to the segment groups it uses, which say how each
  piece works.
- **A segment group mockup states how its segments work, once,** in
  `docs/design/segment-groups/<group>/`, such as
  `segment-groups/git.essentials/`: its segments, each with its text, its
  conditions and their tags and defaults; its order and join rules; whether
  it backfills; and how its segments shrink, if they support it.
- **Facets have no folder.** A facet is a tag on segments; each segment
  group mockup names the facet of each segment.
- **Each folder holds** `purpose.md`, `mockup.md`, `CHANGELOG.md` and
  `research.md`, from the template for its kind: `presets/_template/` or
  `segment-groups/_template/`. `purpose.md` says why it exists and what it
  must do: the problems it solves, its goals and non-goals, and later its
  own requirements. `mockup.md` holds its status, version and whether it is
  implemented, in its front matter, and how it looks and works. No
  `README.md`, agreed with the maintainer on 2026-12-18: it copied the
  mockup's status and version, which went stale, and held little else.
- **A new version is an edit to `mockup.md`:** its version raised and its
  status set back to `proposed`; the changelog says what changed and why,
  and names the commit holding the version before.
- **A segment group mockup meets six requirements:** the standard look
  first; every variant that looks different, one per kind, such as calm,
  warn, critical, narrow, falling to a second line and shrinking; prose for
  each variant; the logic stated once; each variant a test once code exists;
  cheap to keep.
- **Every variant is a test,** and so is each preset's one mockup: a fixture
  harness snapshot in, the composite out.
- **Status is `draft`, `proposed` or `accepted`.** Only the maintainer moves a
  mockup to `accepted`.

## Why

- Seeing the composite is how the maintainer decides; one mockup per preset
  shows the whole picture, without the maintenance of variants, which
  belong to the segment groups.
- Each fact lives in one place: a segment's conditions and shrinking are
  written once, in its segment group, and every preset that shows it links
  there.
- Segment groups, not facets, own layout and shrinking (ADR-0018), so they are
  the unit whose design is stated; a facet only tags.
- Carried over from ADR-0011: plain text in a code block is what the composite
  prints, so a mockup is close to the real thing at almost no cost; logic
  beneath it gives the code and its tests a precise target.

## Alternatives

- **A folder per view,** ADR-0011. Superseded: see *Problem*.
- **Presets only, with each segment's logic inside each preset.** Rejected: a
  segment's design would be written once per preset and drift.
- **A preset mockup in every variant.** Rejected, agreed with the maintainer:
  annoying to maintain, since any segment group's change would change it;
  one picture is enough to see a preset.
- **No preset mockup at all, a definition only.** Weighed: little to
  maintain, but no picture of the whole preset before code exists.
- **A `README.md` in each folder,** as ADR-0011 had. Replaced on
  2026-12-18 by `purpose.md`: the README's only content of its own was the
  problems, goals and non-goals; the rest copied the mockup. Also weighed
  for the file: `requirements.md`, which collides with
  `docs/requirements.md`; `design.md` and `reasoning.md`, which overlap
  the mockup and its research; for the mockup, `spec.md` and `design.md`.
- **A folder per facet.** Rejected: a facet is a tag, and places nothing.
- **One shared file for every segment's logic.** Rejected: it grows without
  limit, and a segment group's changelog and research would have no home.

## Tradeoffs

**Cons**
- A change to a segment group can change each preset's one mockup, which then
  needs redrawing; its test catches it.
- Color and emphasis do not show in plain text, so prose and the logic carry
  them, and a terminal check is still needed.

## Follow-up

- Retire `docs/design/views/`: `slim.core`'s accepted mockup becomes the basis
  of `presets/balanced/`, and `slim.minimal` is retired.
- Write the two templates.

## Revisit When

Mockups stop matching what the code prints, a fact about a segment group has
to be written in more than one place, or the templates cost more than the
designs they describe.

## References

- ADR-0017, ADR-0018, ADR-0019.
- [mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md).
- Requirements R37 to R43.
