---
type: decision
title: Stay on v0.x until stable, MVP included
decided: 2026-12-17
stage: draft
reopen_trigger: Breaking changes have stopped for a sustained time and the settings, the command line and the harness snapshot handling are relied on as they are.
---

# ADR-0012: Stay on v0.x until stable, MVP included

## Summary

Every release is v0.x, for a long time: through the MVP and well past it.
v1.0 comes when Luma HUD is stable and breaking changes have become
unlikely, not when the MVP is complete.

## Problem

A 1.0 tells people the settings, the command line and the behavior will not
break without warning. Luma HUD will ship small releases early (the
[release plan](../design/release-plan.md)), and much of what it shows is
still being tuned against real use: thresholds, pace, the starting point.
Settings keys and views may change shape as that use teaches us.

## Decision

- **Releases are v0.x**, numbered in order: v0.1, v0.2, and on, past v0.9
  to v0.10 and beyond as needed.
- **The MVP does not mean v1.0.** Completing the MVP is a v0.x release like
  any other.
- **v1.0 is a separate decision**, recorded when Luma HUD is stable:
  breaking changes have stopped, and the settings, the command line and the
  handling of the harness snapshot are relied on as they are.
- **Breaking changes in v0.x are allowed but announced** in the release
  notes, with what to change.

## Why

- Under semantic versioning, 0.x says "may still change", which is the
  truth while the numbers and views are tuned by use.
- Tying 1.0 to the MVP would promise stability on a date rather than on
  evidence.
- Small, frequent releases need a version line that can run long without
  implying more than it should.

## Alternatives

- **v1.0 at the MVP.** Rejected: the MVP completes the feature set, not the
  tuning; settings and views would likely break after it.
- **Calendar versions.** Rejected: they say when, not how stable, and the
  question users ask is whether an upgrade will break their setup.

## Revisit When

Breaking changes have stopped for a sustained time and the settings, the
command line and the harness snapshot handling are relied on as they are.
