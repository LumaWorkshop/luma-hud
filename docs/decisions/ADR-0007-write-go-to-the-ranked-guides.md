---
type: decision
title: Write Go to the ranked guides, checked by scripts/check
decided: 2026-12-17
stage: draft
reopen_trigger: A real disagreement between two of the four guides is settled in a way the ranking does not predict, or the linter floor produces findings whose only answer is to turn a linter off.
---

# ADR-0007: Write Go to the ranked guides, checked by `scripts/check`

## Summary

Luma HUD's Go is written against four published guides in a fixed order:
Google's Go Style Guide, then Go Code Review Comments, then Effective Go,
then Uber's guide, with Go Proverbs as the tiebreaker. Everything a linter
can enforce is enforced by `scripts/check`, which continuous integration
runs as-is. Two policies copied into [docs/policy](../policy/) carry the
detail.

## Problem

ADR-0001 chose Go. Nobody disputes what good Go looks like; they dispute
which document says so. Effective Go, Go Code Review Comments, Google's Go
Style Guide and Uber's guide are all authoritative and all still published,
and they contradict each other on naked returns, receiver naming, error
wrapping and when to define an error type. Four guides with no ranking is
four answers and a shrug.

The guides are also large, about 130,000 tokens together, and roughly half
of what they say is mechanically checkable. A rule a linter checks should not
be spending anyone's attention, human or agent.

The Luma family has already written its ranking and its linter floor down.
They were written for other tools, so adopting them here means copying them
in, not pointing at a repository most readers cannot open. The guides
themselves cannot be copied: three are Creative Commons Attribution and one
is Apache-2.0, and carrying any of them would bring attribution obligations
into this repository.

## Decision

- **Two policies are adopted and vendored** under [docs/policy](../policy/):

  | Policy | What it settles |
  | --- | --- |
  | [writing-go](../policy/writing-go.md) | The four guides, what each is for, which wins when they disagree, how to read them without spending a context window, and that a departure is recorded or does not bind |
  | [mechanical-floor](../policy/mechanical-floor.md) | `go vet`, the `scripts/check` script, the `.golangci.yml` for golangci-lint v2, and which linters are deliberately left out |

  The copies are the binding text. They were adjusted only in paths, in link
  form, and in a note at the top of each saying where they came from.
- **The ranking**, for any question the linters do not settle: Google's Go
  Style Guide first, then Go Code Review Comments, then Effective Go, then
  Uber's guide. Go Proverbs break ties. Effective Go is silent on anything
  added after 2009 and its silence is never a position.
- **The mechanical floor comes first.** `scripts/check` runs `go build`,
  `go vet`, `go test`, `golangci-lint run` and a `gofmt -l` wrapper that
  fails on unformatted files. Continuous integration runs the script, never
  its own copy of the commands. The golangci-lint version is pinned in CI.
- **The linter list is the policy's starting list**, including its
  deliberate omissions. In particular `gochecknoglobals` and `gochecknoinits`
  stay off until the command-line library is chosen, since a Cobra-style
  layout is built from package-level variables and `init()`. Turning on any
  omitted linter, or adopting `gofumpt`, is a decision to record.
- **Guides are cached locally**, under `~/.cache/luma/luma-hud/go-guidelines/`,
  fetched as source rather than rendered pages, refreshed when the recorded
  date is not today, and never committed.
- **What outranks the guides** is a decision record of this repository that
  is in force: `provisional` or `stable`. A `draft` is a proposal. The
  standard library is evidence, not authority. What the code already does is
  not an argument.
- **Choices the guides leave open are recorded as they arise**: package
  layout beyond `cmd/` and `internal/`, where errors are wrapped, how table
  tests name their cases, what goes in a constructor versus an option. Until
  recorded and in force, a choice does not bind.

## Why

- **A ranking is the one thing the sources cannot provide**, and it is what
  turns four guides into guidance. Google's ranks first because Code Review
  Comments now describes itself as "a laundry list of common style issues,
  not a comprehensive style guide" and points at Google's as the longer
  treatment.
- **Half the guidance belongs in a tool.** Seventeen of Code Review
  Comments' thirty-one rules and about a third of Uber's guide are checkable
  by linters already configured in the policy. Enforcing them mechanically
  is the cheapest thing this record asks for, and it is what makes the rest
  affordable.
- **Copying the policies and pointing at the guides** puts one licence in
  this repository and lets anyone who can read it read the rules. The cost,
  that a fresh clone has URLs and nothing else, is paid down by the local
  cache.
- **A pinned linter version** keeps a new release from failing a build that
  touched nothing, which is how teams learn to ignore a linter.

## Alternatives

- **Pick one guide.** Rejected: each is incomplete, and the family's ranking
  already names what each is for.
- **Write Luma HUD's own distilled guide now.** Deferred: it would be rules
  invented from reading rather than from cases. The open choices are
  recorded as they arise instead.
- **Vendor the guides.** Rejected for the licence reason above, and because a
  copy goes stale with nothing to say so.

## Tradeoffs

**Cons**
- The ranking has not yet been tested against a disagreement that mattered in
  this codebase. The first real conflict may reorder it; that is the reopen
  trigger.
- Two documents to keep in step with the family's versions by hand. A change
  upstream is a deliberate re-copy, with the note at the top updated.

## Follow-up

- Phase 0 of the roadmap writes `scripts/check` and `.golangci.yml` from the
  mechanical-floor policy and pins the golangci-lint version.
- When the command-line library is chosen, decide whether `gochecknoglobals`
  and `gochecknoinits` can be turned on.

## Revisit When

A real disagreement between two of the four guides is settled in a way the
ranking does not predict, or the linter floor produces findings whose only
answer is to turn a linter off.
