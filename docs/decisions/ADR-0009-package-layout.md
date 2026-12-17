---
type: decision
title: Package layout, with each harness behind its own package
decided: 2026-12-17
stage: draft
reopen_trigger: A second harness is added and its parsing does not fit one package that returns the normalized snapshot, or a package in this layout grows a second job.
---

# ADR-0009: Package layout, with each harness behind its own package

## Summary

One command under `cmd/`, seven packages under `internal/`, fixtures under
`testdata/`. Each harness gets its own package under `internal/harness/`,
which turns the harness snapshot into the normalized snapshot. Segments see
only the normalized snapshot, never a harness snapshot.

## Problem

ADR-0007 says the Go guides leave package layout beyond `cmd/` and
`internal/` open, and that an open choice is recorded before it is made
twice. The layout also has a need of its own: nothing in the first release
may rule out another harness (R32), and a second harness should need only a
new source for the normalized snapshot, with no change to the segments (R36). The
layout is where that seam either exists or does not.

## Decision

```
cmd/luma-hud/                 main: read stdin, render, print, exit
internal/snapshot/            the normalized snapshot type
internal/harness/claudecode/  builds it from Claude Code's harness snapshot
internal/segment/             the segment interface, one file per segment
internal/render/              joins segments: separator, gauge, color, fallback line
internal/config/              paths and settings resolution (ADR-0008)
internal/collect/             collected values, each with a deadline and a cache
testdata/claudecode/          fixture harness snapshots, one folder per harness
scripts/check                 the mechanical floor (ADR-0007)
```

- **Imports go one way.** `snapshot` imports nothing of Luma HUD's.
  `harness/*` imports `snapshot`. `collect` imports `snapshot` at most.
  `segment` imports `snapshot` and `collect`. `render` imports `segment`,
  `snapshot` and `config`. Only `cmd/luma-hud` imports `harness/*`.
  Nothing imports `render` but `cmd/luma-hud`.
- **Each harness package exports one entry point**, roughly
  `Parse(io.Reader) (snapshot.Snapshot, error)`. Null and absent fields are
  resolved there, as that harness documents them.
- **`internal/harness/` holds no code** until a second harness exists. A
  shared `Harness` interface is written then, from two real cases.
- **No `pkg/`.** Nothing here is a library for others.

## Why

- **The seam R32 and R36 ask for is a package boundary.** If segments cannot
  import a harness package, they cannot come to depend on the fields of
  Claude Code's harness snapshot, and a second harness is a sibling folder and a choice in
  `main`.
- **`harness` is the glossary's word** for exactly this. "Plugin" and
  "extension" were weighed and rejected: both suggest code loaded at run
  time or written by others, which this is not, and Claude Code has plugins
  of its own.
- **Nesting under `internal/harness/` now** costs nothing and means a second
  harness moves no code.
- **One direction of imports** keeps cycles out and makes each package
  testable with fixtures alone.
- **`collect` stands apart** because it is the only code that costs time on
  every update. Apart, it is easy to give a deadline and to measure.
- **An interface waits for its second user.** With one harness, its shape
  would be a guess. The ranked guides say to define an interface where it is
  consumed, when it is needed.

## Alternatives

- **`internal/claudecode/`**, flat. Fine for one harness; a second means
  moving it. Rejected for that.
- **`internal/plugins/claudecode/` or `internal/extensions/claudecode/`.**
  Rejected: the words promise run-time loading and third-party code, and
  neither is in the glossary.
- **Segments read the harness snapshot directly.** Fewer types. Rejected: it
  ties every segment to Claude Code and breaks R36's check.
- **Fixtures inside each package's own `testdata/`.** The Go default.
  Rejected for the corpus because `harness`, `render` and end-to-end tests
  all read the same files. A package may still keep small fixtures of its
  own.

## Tradeoffs

**Cons**
- A normalized snapshot type to keep in step with each harness snapshot,
  field by field.
- Seven packages before there is much code in any of them.

## Assumptions

- A second harness can be described by the same normalized snapshot,
  possibly with fields it leaves empty. If not, this record is reopened.

## Follow-up

- Decide how the renderer chooses a harness when a second one is added.

## Revisit When

A second harness is added and its parsing does not fit one package that
returns the normalized snapshot, or a package in this layout grows a second
job.

## References

- ADR-0007, *Write Go to the ranked guides*: open choices are recorded.
- [requirements.md](../requirements.md), R32 and R36.
- [glossary.md](../glossary.md), *Harness*, *Harness snapshot*,
  *Normalized snapshot*, *Segment*, *Collected*.
