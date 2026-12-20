# Views and presets: work

The steps of designing and building views and presets (v0.6, phase 7),
and where each stands. The questions each step answers, and their
answers, are in [research.md](research.md). The agent's side of views is
designed already, in the agent interface (AR19 to AR22, AR34).

| Step | Status | What |
|---|---|---|
| 1 | Done 2026-12-19 | **Agree first,** from the roadmap: the commands' names; the setting that asks before unsaved changes are lost; whether Luma HUD ships views of its own |
| 2 | Done 2026-12-19 | **Design views:** what a view file holds and where; the view in use per session; unsaved changes; the starting point; each view's own line max; the *meta* facet's segment group, mocked up; ADR-0018 amended for the line max |
| 3 | Done 2026-12-19: [plan.md](plan.md) | **The plan,** reviewed |
| 4 | Done 2026-12-19: v0.6.0 | **Build,** then `scripts/skill-test` with views scenarios, once the maintainer approves; then the release |

## Where we are

**v0.6.0 is released, 2026-12-19: every step is done.** Next is v0.7,
display choices (roadmap, phase 8). What follows is how it got here.

*2026-12-19.* Step 1: the commands' names agreed, and presets made views
built into Luma HUD (research.md, *Agreed*). The old slim and full views
archived to `archived/`, so this folder is v0.6's home. The setting
that asks before unsaved changes are lost agreed, `view.unsaved_changes`.
Whether Luma HUD ships views of its own answered: only presets, followed
until saved over. **Step 1 is done.** Step 2, designing views, begun: V5, a file per view
in `views/<name>.toml` with the version that wrote it; V8, the model of
the view in use as a setting and unsaved changes as `config.toml`'s. The setting
is `view.active`. V7: the starting point is the view active everywhere, no
setting of its own. V6: a view's own line max, `layout.line_max`; with no view active,
the balanced preset. ADR-0018 amended for it, with the maintainer's approval. V9: the view on the line,
`view: reviewing*`, off in every preset, on its own line when turned on, through `starts_new_line`, a property
any segment group may have;
AR39 for the agent explaining the two line maxes. The *meta*
segment group's mockup, `segment-groups/meta_overview/`, provisional;
a view loaded for one session reads `session: minimal`.
Step 2 is done. Step 3, the plan, approved the same day: the build order and choices
1 to 7 ([plan.md](plan.md)). Step 4, the build: slices 1 to 7 built the same day, `starts_new_line`,
presets as data, the view layer, unsaved changes, `hud view`, the *meta*
facet and the skill; decisions made while building in plan.md, approved. Slice 8:
`scripts/skill-test --all`, all 15 passing, which found that a preset
could not carry its own line max: `detailed` v3 sets `layout.line_max = 2`,
agreed. Slice 9, the release, v0.6.0, prepared the same day and tagged once the
maintainer approved.
