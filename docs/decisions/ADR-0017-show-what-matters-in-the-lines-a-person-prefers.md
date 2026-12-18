---
type: decision
title: Show what matters, in the lines a person prefers
decided: 2026-12-18
stage: draft
supersedes: ADR-0003
reopen_trigger: People find the composite changing on its own more distracting than useful, or the preferred line max proves to be a limit people want enforced.
---

# ADR-0017: Show what matters, in the lines a person prefers

## Summary

Each segment shows never, always, or when relevant, by conditions Luma HUD
curates for it; required segments always show. Presets set many segments in
one step. The composite shows what the person asked for, in as few lines as
it can, guided by the person's preferred line max, one line by default: a
segment group that does not fit falls to the next line, and only at the max
do segments that support it shrink. Nothing asked for is lost; when it does
not fit, the agent works with the person to fix it.

Supersedes ADR-0003, which split views into slim and full. Agreed with the
maintainer on 2026-12-18, through
[mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md).

## Problem

ADR-0003 kept the composite to one line by splitting views into a slim view,
always shown, and full views a person summons for detail. Designing the full
views showed the split was heavy for what it bought: the status line takes no
input, so every summons is a typed command; it redraws only on an update; a
command does not know its session; and each view is designed whole, so views
multiply with every need. What a person wants is to see more about one
concern when it matters, and less the rest of the time, without having to
know what is best.

## Decision

- **Each segment shows never, always, or when relevant.** *Relevant* means
  when any of its ticked conditions is true. Conditions are curated by Luma
  HUD, a few per segment, never written by a person; they are joined by *or*,
  may take a number, and each carries a tag: warn, critical or situational.
  Each segment's choice and conditions have a curated default, which is the
  best practice.
- **Required segments always show,** so the composite is never blank. For
  now, only the model.
- **A facet can be turned off as a whole,** turning off all its segments.
- **Presets set many segments in one step,** by the tags on their
  conditions: minimal, balanced and detailed, names to revisit.
- **The composite shows what the person asked for, in as few lines as it
  can** (R1). Few lines is a preference, not a goal to chase: nothing is
  squeezed oddly to save a line.
- **The preferred line max guides; it is never enforced on the person.** One
  line by default, one setting for everywhere. Fitting follows one order:
  1. The segments of a segment group always share a line (R37).
  2. A group that does not fit falls to the next line, while that stays
     within the preferred line max (R38). With backfill, later groups fill a
     gap an earlier one left, unless a group's design disables it.
  3. At the max, segments that support shrinking shrink, by their own design
     (R39). The agent never shrinks anything.
  4. If that is not enough, the composite goes past the max. Nothing asked
     for is lost (R40).
- **The agent works with the person when something does not fit:** it
  suggests what could be removed, offers to raise the preferred line max, or
  helps cancel the request, and asks. It never decides on its own
  (principle 11).
- **Every line fits the terminal,** from the width the harness gives, so the
  harness never cuts one (R2).

## Why

- Principle 10: a person controls what matters and how much room it takes;
  how it is displayed is mostly Luma HUD's. Never, always or relevant is
  control over what matters; curated conditions and layout keep display
  Luma HUD's.
- Principle 11: help the person get what they asked for. A limit that hides
  what was asked for refuses the person; a preference that guides the agent
  helps them.
- Principle 7, meaningful change over continuous reporting: *relevant* shows
  a segment when it matters and hides it when it does not.
- One shape for every segment replaces two kinds of view, two defaults,
  separate commands and reserved names, and needs no combination designed by
  hand: the preferred line max and priority order decide what fits.
- The harness cuts a long line's end blindly, which for a branch loses the
  part that tells parallel agents apart, and its `*`; fitting first, by
  falling and then by designed shrinking, keeps what matters.

## Alternatives

- **Slim and full views,** ADR-0003. Superseded: see *Problem*.
- **One flat list of views of any height, tabbed through.** Rejected: a tall
  view left up costs rows all session, and needs an auto-return rule that
  rebuilds the split.
- **Importance and urgency as two axes, filtered by a global "how early".**
  Replaced by each segment's never, always or relevant: importance became
  the default, urgency became conditions, how early became presets.
- **A hard line limit that hides what does not fit.** Rejected: it refuses
  what the person asked for.
- **Wrapping a group, or leaving it to the harness's cut.** Rejected: one
  breaks the group, the other loses its end.

## Tradeoffs

**Cons**
- The composite changes on its own as segments turn relevant, which can
  distract; growing and shrinking lines, and groups moving with backfill,
  are to be tested in use.
- Every segment needs its conditions designed, and every group its shrinking.
- `render` must know the preferred line max, to decide when to shrink.

## Revisit When

People find the composite changing on its own more distracting than useful,
or the preferred line max proves to be a limit people want enforced.

## References

- [mvp-pivot-proposal.md](../design/mvp-pivot-proposal.md): the proposal,
  its open questions and dead ends.
- Requirements R1, R2, R22 to R24, R37 to R45.
