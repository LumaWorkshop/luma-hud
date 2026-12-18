---
type: decision
title: Render in a short-lived process, with no background service
decided: 2026-12-17
stage: draft
reopen_trigger: A segment in the starting point needs state that cannot be kept in a small per-session cache, or a measured render cannot meet R7 without a warm process.
---

# ADR-0002: Render in a short-lived process, with no background service

## Summary

Each update is one run of `luma`: read the harness snapshot, collect, print, exit.
Nothing runs between updates.

## Problem

Several tools in the field keep a process alive, or spawn a collector and a
sandboxed renderer on every update. A background service would let Luma HUD keep
state and warm caches, at the cost of something to install, start, stop and
debug on every platform, and of a second way for the HUD to be wrong.

## Decision

We will render in a short-lived process started by the harness. What must
survive between updates lives in small files keyed by session, removed when
stale (R12).

## Why

- The harness's execution model is one command per update; matching it means
  no lifecycle of Luma HUD's own.
- A fresh process cannot be stale, leak or wedge; if it fails, the next
  update tries again (R9).
- A Go binary starts fast enough that a warm process buys little (ADR-0001).

## Revisit When

A segment in the starting point needs state that cannot be kept in a small per-session
cache, or a measured render cannot meet R7 without a warm process.
