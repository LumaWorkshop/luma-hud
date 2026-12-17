---
type: decision
title: Design the command line against clig.dev, with the house policies copied in
decided: 2026-12-17
stage: draft
reopen_trigger: A policy in docs/policy is found to contradict a requirement, or the renderer's always-exit-0 rule stops being what the harness needs.
---

# ADR-0006: Design the command line against clig.dev, with the house policies copied in

## Summary

Anything a person types to Luma HUD or reads back from it is designed against
the Command Line Interface Guidelines at [clig.dev](https://clig.dev). The
choices clig.dev leaves open are settled by five policies copied into
[docs/policy](../policy/): the guidelines policy itself, the help style guide,
output patterns, exit codes, and the marks for state. Luma HUD uses the glyph
mark set, and its exit codes are 0, 1 and 2, with one recorded exception for
the renderer.

## Problem

Luma HUD has a command line: `luma-hud` as the renderer, and companion
commands a person types (ADR-0005). Every command-line tool answers the same
questions: how help is laid out, what a refusal says, what an empty result
looks like, what a non-zero exit means, how state is marked in a listing.
Answered freshly each time, they are answered differently each time, and a
tool ends up speaking several dialects that no one reader ever sees side by
side.

The Luma family has already written its answers down as a set of policies.
They were written for other tools, so adopting them here means copying them
in, not pointing at a repository most readers cannot open.

The guidelines themselves cannot be copied. clig.dev is licensed CC BY-SA
4.0, so a summary of it is a derivative work that would carry a second
licence into this repository. It is pointed at and read whole.

## Decision

- **clig.dev is the baseline** for every command, verb, flag and message.
  Before adding or changing one, read it as
  [command-line-interface-guidelines](../policy/command-line-interface-guidelines.md)
  says: cached locally under `~/.cache/luma/luma-hud/`, never committed,
  read whole once per session.
- **Five policies are adopted and vendored** under [docs/policy](../policy/):

  | Policy | What it settles |
  | --- | --- |
  | [command-line-interface-guidelines](../policy/command-line-interface-guidelines.md) | How to read clig.dev, what outranks it, and that a departure is recorded or does not bind |
  | [command-line-style-guide](../policy/command-line-style-guide.md) | The two help templates, naming a command, decoration, and worked examples |
  | [output-patterns](../policy/output-patterns.md) | What a command prints when it runs: the decision tree, the three slots, and a catalog of patterns |
  | [exit-codes](../policy/exit-codes.md) | One set of codes per tool; a subcommand draws a subset and never redefines a number |
  | [ascii-styleguide](../policy/ascii-styleguide.md) | Six marks for state in two sets, and the rules that keep them readable |

  The copies are the binding text. They were adjusted only in paths, in link
  form, and in a note at the top of each saying where they came from.
- **Luma HUD uses the glyph mark set**: `○ ◐ ✔ ↪ ⊘ ✘`. Never the basic set,
  and never both.
- **Luma HUD's exit codes** are `0` fine, including nothing to do; `1`
  refused, or something is wrong; `2` could not run. The mapping lives in one
  place in the code. A new outcome adds a code; it never reuses one.
- **The renderer always exits 0.** The harness shows the status line only
  when the command exits 0, so a renderer that reported a failure with a
  non-zero code would blank the line, which is the worst thing it can do
  (R9). Instead it prints the fallback line and exits 0, and writes what went
  wrong to standard error, which the harness logs under `--debug`. This is a
  deliberate departure from clig.dev's exit-code contract, confined to the
  one command the harness runs. Companion commands follow the contract.
- **What outranks clig.dev** is a decision record of this repository that is
  in force: `provisional` or `stable`. A `draft` is a proposal and outranks
  nothing. What the code already does is not an argument.
- **Departures are recorded.** Where Luma HUD does something clig.dev or a
  policy would not, a record says why. Until recorded and in force, it does
  not bind.

## Why

- **One set of answers, written down, is cheaper than many good answers
  improvised.** Every command then looks like every other, and a reader
  learns the tool once.
- **Copying rather than pointing** means the policies arrive with a clone of
  this repository and can be read by anyone who can read it. The family's
  version of these policies lives where most readers cannot see it.
- **Pointing rather than copying clig.dev** keeps this repository under one
  licence. The cost, that a fresh clone has a URL and nothing else, is paid
  down by the local cache the guidelines policy describes.
- **The glyph set** matches the HUD itself, which already uses Unicode block
  glyphs for its gauge, and it is narrower, which matters in the one-line
  HUD and in the full view. Its marks come from old, widely covered
  Unicode blocks, which is what R4's stock-font requirement needs.
- **Three exit codes** are what the style guide's template assumes, and
  nothing in the first release fails in a way that needs a fourth. Adding
  one later is additive.
- **The renderer exception** follows from how the harness works, not from
  preference. A status line that disappears on error tells the person less
  than one that shows the model name and nothing else.

## Alternatives

- **Summarise clig.dev here.** Rejected for the licence reason above.
- **Point at the family's policies where they live.** Rejected: most readers
  of this repository cannot open them.
- **The basic mark set, `[ ] [~] [x] [>] [-] [!]`.** Rejected for width, and
  because `[x]` for done beside the gauge's block glyphs would mix
  vocabularies on one screen. Reopen if the glyph set shows as tofu for a
  meaningful share of users.
- **Non-zero exit from the renderer on failure.** Rejected: it blanks the
  status line.

## Tradeoffs

**Cons**
- Five documents to keep in step with the family's versions by hand, since
  nothing here fetches them. A change upstream is a deliberate re-copy, with
  the note at the top of each file updated.
- The worked examples in the style guide and output patterns are output from
  sibling tools, not from Luma HUD. They are kept because the policies'
  own rule is that an example must be real output, and Luma HUD has none yet.
  Replace them with Luma HUD's own once it has them.

## Follow-up

- When the first companion command exists, add its real output to
  [output-patterns](../policy/output-patterns.md) and retire a borrowed
  example.
- Phase 0 of the roadmap wires a shape check over every message the tool can
  print, as section 5 of the output patterns policy describes.

## Revisit When

A policy in docs/policy is found to contradict a requirement, or the
renderer's always-exit-0 rule stops being what the harness needs.
