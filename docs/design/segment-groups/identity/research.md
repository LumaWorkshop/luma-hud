# `group.identity` research

What was tried, measured or weighed for this segment group alone: evidence
and options, not the design, which is in its [mockup](mockup.md)
(ADR-0020). Research that applies to every segment group belongs in the
`research-*.md` documents in `docs/design/` instead.
**Draft, awaiting the maintainer's review.**

## Catalog rows

The rows of the [catalog](../../agent-session-data-catalog.md) considered
for this segment group. Research flows both ways: when this research sets
or corrects a value, update the catalog row and cite this document; when
the catalog's value is newer, update this table and cite the catalog.

| Catalog row | Value | Segment | Why |
|---|---|---|---|
| Model and version | Core | `model.name` | The wrong model for the job wastes tokens and money, or gives work to redo |
| Reasoning effort | Core | `model.effort` | Max on a simple edit burns tokens and time; low on hard reasoning gives shallow work |
| Extended thinking enabled | Undetermined | None | Not rated yet; a candidate segment of this group |
| Fast mode enabled | Undetermined | None | Not rated yet; a candidate segment of this group |
| Model switches | Undetermined | None | Needs hooks; not rated yet |

## Open questions

None beyond the mockup's.

## Dead ends

- **Effort as part of the required model,** and the name `model_effort`:
  see the proposal, P20.
