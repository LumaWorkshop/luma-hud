---
type: decision
title: Render what the harness gives before reading anything else
decided: 2026-12-17
stage: draft
reopen_trigger: A segment in the starting point needs a value the harness snapshot does not carry and the harness shows no sign of adding.
---

# ADR-0004: Render what the harness gives before reading anything else

## Summary

The first release renders from the harness snapshot, plus Git. It parses no
transcript, keeps no running totals, uses no network and computes no cost.

## Problem

Small hand-written status lines often keep their own token counters in temp
files, because the harness once reported little. Most tools in the field parse the transcript, scan
`~/.claude`, or call the network on the render path. The harness snapshot now carries
model, context, cost, usage windows, effort, workspace and more, and the harness
measures context used the way its own compaction does.

## Decision

We will treat the harness snapshot as the source for every native value and show the
harness's figure wherever it has one (R14, R33). Git is the one collected source
in the first release, under a deadline and a cache (R8, R12). Transcript
parsing, telemetry and integrations wait for a segment that cannot be built
without them, and are offered first as segments people turn on, never in the starting point.

## Why

- Native values are facts as the harness reports them; a recomputed value can
  only match or disagree, and when it disagrees the HUD is wrong (R14).
- Transcript formats are version-sensitive, as the catalog notes, and
  parsing them costs time on every update (R7).
- Hand-kept counters overcount after compaction, which is what keeping
  one's own totals leads to.

## Tradeoffs

**Cons**
- Daily cost, cache-hit rate and context broken down by source need the
  transcript or a scan of the harness's directories, so they are not in the
  first release.

## Revisit When

A segment in the starting point needs a value the harness snapshot does not carry and the harness
shows no sign of adding.
