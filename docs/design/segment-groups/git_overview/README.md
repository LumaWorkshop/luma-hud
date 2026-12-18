# `group.git_overview` segment group

Where the work is going: the branch, and the state of the work on it.
Segments of the Git facet, kept together on one line.

| | |
|---|---|
| Kind | Segment group (ADR-0018, ADR-0020) |
| Mockup | None yet |
| Status | `draft` |
| Implemented | In part: the branch and `*` shipped in v0.2, as segment parts of `slim.core` v5 |

Named `group.git_overview` by the maintainer on 2026-12-18: more than the
branch. The folder is named for the segment group without its `group.`
prefix.

## Files

- [research.md](research.md): what was weighed for this group, including
  the candidate marks.

Its mockup, changelog and the rest come from
[`segment-groups/_template/`](../_template/) when its mockup is started
(ADR-0020). Much of `slim.core`'s branch research is to be
copied here meanwhile: [views/slim.core/research.md](../../views/slim.core/research.md),
*The branch segment*.
