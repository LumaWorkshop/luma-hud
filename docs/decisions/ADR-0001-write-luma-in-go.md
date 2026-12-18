---
type: decision
title: Write Luma HUD in Go
decided: 2026-12-17
stage: draft
reopen_trigger: A measured render of the starting point misses the budget in R7 for reasons the language causes.
---

# ADR-0001: Write Luma HUD in Go

## Summary

Luma HUD is a Go program, shipped as one native executable per platform.

## Problem

The harness runs the renderer on every update, so startup cost is paid hundreds
of times a session. The field's most-starred tools are JavaScript, and
ccstatusline's own measurements put their launcher at 200 ms pinned to 1 s
unpinned before any rendering happens. Luma HUD must install without a runtime
(R13) and render within the harness's debounce (R7).

## Decision

We will write Luma HUD in Go and distribute a native executable for each
supported operating system and CPU architecture.

## Why

- Go starts fast enough that the renderer's cost is the work, not the
  launch, which is what R7 needs.
- One binary per platform with no runtime satisfies R13 and keeps R30 and
  R31 cheap through cross-compilation.
- Bounded concurrency and cancellation are built in, which collection
  deadlines (R8) need.
- The full comparison, including Rust, Python and TypeScript, is in
  [programming-language-selection.md](../design/programming-language-selection.md).

## Alternatives

- **Rust.** Comparable startup and possibly a smaller footprint, at greater
  implementation effort for a tool that mostly reads, formats and prints.
- **Bash and jq**, as minimal status lines are written. Several `jq` processes per update
  and no path to collection deadlines or caching.
- **Build on Starship.** Starship already renders a Claude Code status line
  from a profile with threshold tables, and its `custom` modules can run a
  command per segment, so Luma HUD could be a Starship profile plus a Go
  program that supplies the segments Starship lacks. Not chosen and not
  ruled out: it would make Starship a dependency to install and keep in
  step with, which cuts against R13, and it would put Luma HUD's layout in
  Starship's hands. This record does not prevent it, since the Go program
  would exist either way.

## Tradeoffs

**Cons**
- Go binaries are larger than C or Rust equivalents; this matters only if
  many separate Luma HUD tools are shipped.

## Revisit When

A measured render of the starting point misses the budget in R7 for reasons the
language causes.
