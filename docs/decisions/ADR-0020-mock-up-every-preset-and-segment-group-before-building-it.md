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
is its segment groups'. The code implements the provisional and stable
designs, and each variant becomes a test.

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
  code implements its version once `provisional` or `stable`.
- **A preset is defined, and has one mockup,** in
  `docs/design/presets/<preset>/`, such as `presets/balanced/`: its
  definition, each segment's choice and the conditions ticked; and one
  mockup, its composite at rest, so it can be seen. No variants and no
  explanation: it links to the segment groups it uses, which say how each
  piece works.
- **A segment group's design states how its segments work, once,** in
  `docs/design/segment-groups/<group>/`, such as
  `segment-groups/git_overview/`: its segments, each with its text, its
  conditions and their tags and defaults; its order and join rules; whether
  it backfills; and how its segments shrink, if they support it.
- **Facets have no folder.** A facet is a tag on segments; each segment
  group's design names the facet of each segment.
- **Each folder holds** `purpose.md`, `design.md`, `CHANGELOG.md` and
  `research.md`, from the template for its kind: `presets/_template/` or
  `segment-groups/_template/`, each holding what *What goes where* below
  says. No `README.md`, agreed with the maintainer on 2026-12-18: it copied
  the status and version, which went stale, and held little else. The file
  for how it looks and works is `design.md`, not `mockup.md`, agreed the
  same day: most of it is explainer and logic, and with purpose and
  research apart it reads as the design. Mocking up remains the act.
- **A new version is an edit to `design.md`:** its version raised and its
  status set back to `draft`; the changelog says what changed and why, and
  names the commit holding the version before.
- **A segment group's design meets six requirements:** the standard look
  first; every variant that looks different, one per kind, such as calm,
  warn, critical, narrow, falling to a second line and shrinking; prose for
  each variant; the logic stated once; each variant a test once code exists;
  cheap to keep.
- **Every variant is a test,** and so is each preset's one mockup: a fixture
  harness snapshot in, the composite out.
- **Status is one of five,** agreed with the maintainer on 2026-12-18,
  replacing `draft`, `proposed` and `accepted`:

  | Status | Means | Code may build it | Set by |
  |---|---|---|---|
  | `draft` | Being written, or written; open questions say what is still undecided | No | The agent, when writing it |
  | `provisional` | Agreed enough to build and try; may change once used | Yes | The maintainer |
  | `stable` | Proven in use; a change needs a reason in the changelog | Yes | The maintainer |
  | `deprecated` | Still built, but being replaced; new work does not depend on it | Yes, until removed | The maintainer |
  | `retired` | No longer built; kept as a record | No | The maintainer |

  The agent says when a draft is ready to review; the maintainer moves it
  to `provisional` when it is agreed. A separate status for an unfinished
  draft, `idea` or `captured`, was weighed and dropped: the open questions
  already say what is undecided.

### What goes where

Agreed with the maintainer on 2026-12-18, so it is never unclear where
something belongs. The same for segment groups and presets.

| File | Holds | Never holds |
|---|---|---|
| **`purpose.md`**: why it exists and what it must do. Apart from the design; changes rarely | The one sentence: what it shows and the decision it informs. Problems it solves, in the person's words. Goals, citing requirements, inferred ones marked *(proposed)*. Non-goals: what it won't show, and why. Later, its own requirements | How it looks or works. Evidence, options weighed, naming history, who agreed what and when |
| **`design.md`**: what it looks like and how it works. Changes with each version | Front matter: version, status, implemented, date. Standard look: the segment group alone. Variants, one per kind, with prose: when it happens, what is styled. Explainer: why this design meets the purpose: grouping, order, joins, where color goes. Logic: segments, conditions, style, joins, placement, shrinking, settings read, widths. Open questions about this design: the question, its options and a lean, until settled | The purpose sentence, problems, goals, non-goals. Ideas for later, which are research's. Whole composites, which are presets'. Neighbors, except one a join rule names. Evidence and sources. Options weighed once settled. Naming history. Who agreed what and when |
| **`research.md`**: why the design is what it is. Grows | Catalog rows considered, with their values. Evidence and sources, including where each number comes from. Options weighed, and why each was kept or dropped. What was agreed with the maintainer, and when. Names weighed. Ideas for later: for after the MVP, with who raised them and what they would need. Dead ends | The design itself. Goals |
| **`CHANGELOG.md`**: the design's versions | Each version: what changed, why, and the commit holding the version before. Status changes | Anything not tied to a version |

- **A design ahead of its code is carried down by the pipeline,**
  [pipeline.md](../design/pipeline.md): the code records the design version
  it draws, and `scripts/check` warns when the design moves past it.
- **When a question is settled,** the design keeps only the answer; the
  options weighed and who agreed move to research.
- **When something fits two files,** it goes in the one that changes least
  often: purpose, then research, then design.
- **`purpose.md` puts its requirements first,** after its one sentence,
  then problems, goals and non-goals: requirements bind and are looked up
  and tested most; the rest is the reasoning behind them. Agreed with the
  maintainer on 2026-12-18.
- **Segment group requirements are numbered `SGR`,** across all segment
  groups, in each group's `purpose.md`: the next is the highest in use plus
  one, and a number is never reused, as with the project's R numbers.
  Agreed with the maintainer on 2026-12-18, over a code per group, such as
  `SGR-CTX1`, which would churn whenever a group is renamed.
- **A segment's settings are all in `design.md`:** its choice, never,
  always or auto, in the Segments table's *Default*; its conditions and
  which are ticked, in the Conditions table; every other setting it reads,
  with its default, in *Settings read*. Why each default is what it is
  belongs in research.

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
  problems, goals and non-goals; the rest copied the design. Also weighed
  for the file: `requirements.md`, which collides with
  `docs/requirements.md`; `design.md` and `reasoning.md`, which overlap
  the design and its research.
- **`mockup.md` for the design,** as ADR-0011 had. Renamed `design.md` on
  2026-12-18: most of the file is explainer and logic, not drawings. Also
  weighed: `spec.md`, which undersells the drawings.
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

- Retire `docs/design/views/`: `slim.core`'s last mockup becomes the basis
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
