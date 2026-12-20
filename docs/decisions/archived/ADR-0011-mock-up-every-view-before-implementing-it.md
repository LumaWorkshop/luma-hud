---
type: decision
title: Mock up every view before implementing it
decided: 2026-12-17
stage: archived
archived: 2026-12-18
archived_reason: Views became saved settings with nothing to mock up; segment groups and presets are mocked up instead, through the pivot proposal.
superseded_by: ADR-0020
reopen_trigger: Mockups stop matching what the code prints, or the template costs more than the views it describes.
---

# ADR-0011: Mock up every view before implementing it

**Archived 2026-12-18, superseded by
[ADR-0020](../ADR-0020-mock-up-every-preset-and-segment-group-before-building-it.md).**
Kept as the record of what was decided and why.

## Summary

Every view is mocked up before it is implemented. Each view has a folder
in `docs/design/views/`, holding its mockups, one file per version, its
changelog and its own research, all from a shared template. A mockup shows
the view first, then its style, explainer and logic. The code implements
the accepted mockup.

*ADR-0010 was an earlier record, withdrawn unreviewed before it was
committed; see [research-segment.md](../../design/research-segment.md),
Dead ends.*

## Problem

A view is easy to talk about and hard to judge until it is seen. Decisions
about segment groups, the separator, the gauge and emphasis have each been
recorded as leanings "to be seen in action". Without a fixed place and
shape for seeing them, a view gets designed in the code, where changing it
is dearer and the reasoning is lost.

## Decision

- **No view is implemented without a mockup**, and the code implements the
  mockup's `accepted` version.
- **Each view has a folder**, `docs/design/views/<view>/`, such as
  `views/slim.core/`, holding a `README.md` that names its purpose,
  current mockup and status; `mockup.md`; `CHANGELOG.md`; and
  `research.md`.
- **A new version is an edit to `mockup.md`**: its version raised and its
  status set back to `proposed`. The changelog says what changed and why,
  and names the commit holding the version before. *Reworded:
  the first form of this record kept each version as its own file.*
- **Every view starts from [_template/](../../design/views/archived/_template/)**: a
  README with the problems the view solves, its goals and its
  non-goals; a mockup with the standard look, every variant as a short
  entry with prose, an explainer, the logic stated once, and open
  questions; a changelog; a research document.
- **A mockup meets six requirements**, in
  [views/README.md](../../design/views/archived/README.md): standard look first; every
  variant that looks different, one per kind; prose for each variant; the
  logic stated once; each variant a test once code exists; cheap to keep.
- **Research for one view lives in its folder**; research for every view
  stays in the `research-*.md` documents.
- **Status** is `draft`, `proposed` or `accepted`. Only the
  maintainer moves a mockup to `accepted`.

## Why

- Seeing the composite is how the maintainer decides; mockups make that the
  first step rather than an afterthought.
- Plain text in a code block is exactly what a slim view prints, so the
  mockup is close to the real thing at almost no cost.
- Explainer and logic beneath the mockup keep the why and the how next to
  the what, and give the implementation and its tests a precise target.
- Versions as files keep the reasoning behind each change, as research keeps
  its dead ends.

## Alternatives

- **Design views in code and review the output.** Rejected: dearer to
  change, and the reasoning lives nowhere.
- **A file per version, the old ones kept.** This record's first form.
  Dropped on 2026-12-17: once each view had a changelog holding the
  reasons, versions as files only duplicated near-identical documents, and
  a fix had to find the right copy. One file, its changelog and Git keep
  the history with less to maintain.
- **All mockups in one flat folder**, `<view>-v<version>.md`. The first
  shape of this record. Rejected: a view's changelog and research had no
  home beside its mockups.

## Tradeoffs

**Cons**
- A document to keep in step with each view. The accepted mockup and the
  code can drift; a test rendering each mockup's states from fixtures would
  catch it.
- Color and emphasis do not show in plain text, so the style table carries
  them, and a terminal check is still needed.

## Follow-up

- A test per variant of each accepted mockup, from a fixture harness
  snapshot, once the renderer exists.

## Revisit When

Mockups stop matching what the code prints, or the template costs more than
the views it describes.
