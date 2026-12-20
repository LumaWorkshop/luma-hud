# `slim.core` research

What was tried, measured or weighed for this view alone, including dead
ends. Research that applies to every view belongs in the `research-*.md`
documents in `docs/design/` instead.
**Draft, awaiting the maintainer's review.**

The candidates for this view, scored segment by segment, are in
[research-hud.md](../../../research-hud.md). Phase 2 uses each for days and
decides by record.

## Catalog rows

The rows of the [agent-session-data-catalog.md](../../../agent-session-data-catalog.md) considered
for this view. Research flows both ways: when this research sets or
corrects a rating, update the catalog row and cite this document; when the
catalog's rating is newer, update this table and cite the catalog.

Ratings set in the catalog on 2026-12-17 from this research and the view's mockup; see its *Why these ratings* lists. Project and worktree remain Undetermined.

| Catalog row | Slim | Full | In this view | Why |
|---|---|---|---|---|
| Model and version | Essential | Essential | Yes | Without it, the wrong model for the job wastes tokens or gives work to redo |
| Reasoning effort | Essential | Essential | Yes | Without it, max effort burns tokens on simple edits; low effort gives shallow work |
| Context percentage | Essential | Essential | Yes | Without it, you keep going past the point where the model works well, and miss a bloated start |
| 5-hour usage | Essential | Essential | Yes | Without it, you hit the limit mid-task and are locked out until reset |
| 7-day usage | Conditional | High | Candidate | Only worth showing when off pace |
| Git branch | High | Essential | Candidate | Wanted, last on the line; needs Git, phase 3, or `worktree.branch` in a harness worktree |
| Worktree | Undetermined | Undetermined | After the MVP | With branch, when a worktree is in play; options in *Worktree with branch* |
| Worktree branch | Undetermined | Undetermined | After the MVP | The branch inside a harness worktree, native |
| Estimated API cost | Conditional | High | Yes | In the five-hour window's place on API-key accounts only |
| Project/repository | Undetermined | Undetermined | Candidate | Before branch, capped at 16; live in research-hud.md |

## How the five-hour window is labelled

Moved on 2026-12-18 to the usage segment group's research,
[segment-groups/usage_overview/research.md](../../../segment-groups/usage_overview/research.md).

## The branch segment, and worktree with branch

Moved on 2026-12-18 to the Git segment group's research,
[segment-groups/git_overview/research.md](../../../segment-groups/git_overview/research.md).

## What context used is for

Moved on 2026-12-18, with the context colors' goal, numbers and the
revisit notes, to the context segment group's research,
[segment-groups/context_overview/research.md](../../../segment-groups/context_overview/research.md).

## The five-hour window: pace

Moved on 2026-12-18, with its goal, its numbers and how the model was
found, to the usage segment group's research,
[segment-groups/usage_overview/research.md](../../../segment-groups/usage_overview/research.md).

## Open questions

See the open questions in [mockup.md](mockup.md).

## Dead ends

None yet.
