# From design to program

How a design change reaches the code, and what the program says about
itself, so the agent never works from a stale copy. The why is in
[research-knowledge.md](research-knowledge.md): the program answers, and
this pipeline keeps its answers true. Agreed with the maintainer on
2026-12-19 (agent-interface/plan.md, slice 1).

## The parts

| Part | Where | What it does |
|---|---|---|
| The design's version | `version:` in each `docs/design/segment-groups/<group>/design.md` | Moves when the design changes, with the reason in its changelog (ADR-0020) |
| The code's version | `DesignVersion` on the segment group, in `internal/segment/` | Says which version of the design the code draws. Recorded downstream, so updating the code is what moves it |
| The check | `tools/designcheck`, run by `scripts/check` | Warns when a design is ahead of its code, never failing, since designing ahead is normal. Fails when the code claims a version its design does not have yet, or a segment group has no design |
| The plain words | `Label` and `About` on each segment and condition, in `internal/segment/` | What `segments`, `explain` and the anatomy say. In the code only, one place. A test fails when one is missing |

`implemented:` in a design's front matter stays the release that built
it, such as `v0.4.2`. Designs never built, such as the presets until
v0.6, have no segment group in the code, so the check skips them.

## When the check warns

```
warning: git_overview is designed at v5, but the code draws v4
```

An agent, asked to bring the code up to the design, follows these steps:

1. **Read the changelog** of that design, from the code's version to the
   design's, and the design's variants that changed.
2. **Change the code** in `internal/segment/` and, where fitting is
   involved, `internal/render/`.
3. **Update the plain words** of every segment and condition whose
   meaning changed. `About` says what a piece is and means, never how it
   is set: `explain` knows the settings.
4. **Make each changed variant a test,** in
   `internal/render/variants_test.go`, drawn exactly as the design shows it.
5. **Update what the program says about itself:** settings and their help,
   if a setting was added or changed.
6. **Set `DesignVersion`** to the design's version.
7. **Run `scripts/check`:** no warning for this design, and every test
   passing.
8. **At the release,** set the design's `implemented:` to it.

## The words: generate, assemble, review

The plain words are made in three hands: the code lists every segment and
condition, so none is forgotten; an agent drafts the words from the
design, for people who know none of Luma HUD's terms; the maintainer
reviews them as people will see them, through `hud segments` and
`hud explain`, and has the final say. The same pattern makes the skill's
`vocabulary.md`.
