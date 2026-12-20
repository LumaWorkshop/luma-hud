# Views and presets: work

The steps of designing and building views and presets (v0.6, phase 7),
and where each stands. The questions each step answers, and their
answers, are in [research.md](research.md). The agent's side of views is
designed already, in the agent interface (AR19 to AR22, AR34).

| Step | Status | What |
|---|---|---|
| 1 | In progress | **Agree first,** from the roadmap: the commands' names; the setting that asks before unsaved changes are lost; whether Luma HUD ships views of its own |
| 2 | | **Design views:** what a view file holds and where; the view in use per session; unsaved changes; the starting point; each view's own line max; the *meta* facet's segment group, mocked up; ADR-0018 amended for the line max |
| 3 | | **The plan,** reviewed |
| 4 | | **Build,** then `scripts/skill-test` with views scenarios, once the maintainer approves; then the release |

## Where we are

*2026-12-19.* Step 1: the commands' names agreed, and presets made views
built into Luma HUD (research.md, *Agreed*). The old slim and full views
archived to `archived/`, so this folder is v0.6's home. Next in step 1:
the setting that asks before unsaved changes are lost, and whether
Luma HUD ships views of its own.
