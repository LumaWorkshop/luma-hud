---
type: decision
title: The renderer collects before it renders, under one deadline
decided: 2026-12-17
stage: draft
reopen_trigger: A segment needs a value it cannot name before it runs, or one deadline for all collection cannot keep a render within R7.
---

# ADR-0015: The renderer collects before it renders, under one deadline

## Summary

Segments never fetch (ADR-0013). Before calling them, the renderer gathers
every collected value the segments that are on declare they need, in
parallel and under one deadline, then works out derived values, such as
five-hour pace, then calls the segments. A value that misses the deadline
or fails is absent, and only the segments that need it hide. In v0.1 the
only collected value is the current time.

## Problem

The release plan names collection as a seam v0.1 must build. v0.1 needs
only the clock, for pace, but v0.2 adds Git, which can be slow, and later
releases add more. If each segment fetched for itself, there would be no
shared deadline (R8), collection could not run in parallel, and segments
could not be tested from fixtures alone.

## Decision

**Declare, then collect**

- **A segment declares the collected values it needs**, by name. The
  renderer takes the union over the segments that are on, and collects
  nothing else: a segment that is off costs nothing.
- **Collection runs in parallel, under one deadline** for the whole render.
  The deadline is set from measurement against R7, not guessed here.
- **A value that misses the deadline, or fails, is absent.** The segments
  that need it hide, or hide the segment parts that need it; the rest of
  the line renders (R8). A failure is logged in the state directory, for
  `luma-hud doctor`.
- **No collector touches the network** on the render path (R10).

**Derive, then render**

- **Derived values are worked out after collection and before segments
  run**: five-hour pace from the harness snapshot and the time; context
  thresholds from tokens used and the auto-compact window. A segment is
  handed the result, never the working (ADR-0013).
- **A derived value whose inputs are absent is absent.**

**Cache**

- **A collector may cache**, keyed by session, with a time to live or a
  change check such as `.git/HEAD`'s modification time, and removed when
  stale (R12). The cache lives in the cache directory (ADR-0008) and is
  never needed for correctness: deleting it costs time, not a decision.
- **v0.1 caches nothing.**

**The collected values**

| Collected value | Source | Used by | From |
|---|---|---|---|
| The current time | The clock | Five-hour pace | v0.1 |
| The repository | The branch from `HEAD`, a file read that is never late; `git status` for uncommitted changes and, on a detached HEAD, `git tag --points-at HEAD`, both under the deadline, both local | Branch | v0.2 |

- **The deadline is 40 ms** for all collection, measured 2026-12-17: `git
  status` takes about 5 ms in a small repository, and a whole render with
  branch about 8 ms, against R7's 50 ms typical and 150 ms ceiling. On the
  roadmap's *To revisit*, for large repositories, where the next step is
  the 5-second cache Claude Code's documentation recommends, not a longer
  deadline: a longer one would slow every render there.
- **What the Git collector reads in time, it keeps.** When `git status`
  misses the deadline, the branch name, read from `HEAD`, still shows, with
  `?` for the unknown state (`slim.core` v5). If the collector has not
  returned a moment after the deadline, the whole value is absent.
- **No cache yet.** At about 5 ms, `git status` on every update costs less
  than a cache would save; a cache waits for a repository where it does
  not.

**Not decided here**

- How memory between updates is kept for stateful pace in v0.5: it is
  state, not cache, and needs its own record (R12, ADR-0002).
- Which collectors run in parallel and which in order, beyond "parallel by
  default".
- **Showing the last good value when one read misses.** Raised by the
  maintainer: for a value that changes slowly, one missed deadline need
  not hide it; for one that changes often, such as branch, a stale value
  would mislead. It bends the glossary's *Unknown*, never guessed from an
  earlier value, so it would need a staleness limit, a mark that the value
  is not fresh (R14), or a choice per value. On the roadmap's *To
  revisit*.

## Why

- **One deadline** bounds the whole render, so the slowest source sets the
  cost, not the sum, and the line is never late (R7, R8).
- **Declared needs** mean collecting only what is shown.
- **Absent, not guessed**, follows the glossary's *Unknown*: never shown
  from an earlier value.
- **Derived values outside segments** keep segments pure, and let pace
  gain memory in v0.5 by changing one producer, not the segment.
- **The clock as a collected value** makes every render reproducible in a
  test: a fixture and a fixed time.

## Alternatives

- **Segments fetch lazily for themselves.** Rejected: no shared deadline,
  no parallelism, impure.
- **A deadline per collector.** Rejected for now: one deadline is simpler
  and bounds the render; per-collector budgets can come if one slow source
  starves the rest.
- **Segments compute derived values.** Rejected: they would need the raw
  inputs and the working, and pace's memory would land in a segment.

## Revisit When

A segment needs a value it cannot name before it runs, or one deadline for
all collection cannot keep a render within R7.

## References

- ADR-0002, ADR-0004, ADR-0008, ADR-0013.
- [requirements.md](../requirements.md): R7, R8, R10, R12.
- [release-plan.md](../design/release-plan.md), *Building without cutting
  corners*.
- [glossary](../glossary.md): *Collected*, *Cached*, *Unknown*.
