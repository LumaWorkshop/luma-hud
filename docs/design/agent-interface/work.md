# The agent interface: work

The steps of designing and building how a person changes Luma HUD by
talking to their agent (v0.5, phase 6), and where each stands. Set by the
maintainer on 2026-12-19. The questions each step answers, and their
answers, are in [research.md](research.md).

| Step | Status | What | Questions |
|---|---|---|---|
| 1 | Done 2026-12-19 | **Name the command:** `/hud`, `/luma-hud`, `/luma:hud` or another, argued for and against at length, with best practice for a suite of plugins or skills, before deciding | A1, A1a |
| 2 | Done 2026-12-19 | **Give the agent a design home,** as a segment group has: purpose, design, changelog and research, with requirements tracked | A2 |
| 3 | Done 2026-12-19, the brain dump open for more | **Write down everything the agent should be able to do,** as requirements | A3, B1 to B11 |
| 4 | Done 2026-12-19, for the MVP: one skill, `hud` | **One skill, or several** | A4 |
| 5 | Done 2026-12-19 | **Design the skill,** with many questions to the maintainer | A5 |
| 6 | Done 2026-12-19: [plan.md](plan.md) | **Make a plan,** then review and iterate on it several times | A6 |
| 7 | Done 2026-12-19: [pipeline.md](../pipeline.md) | **The pipeline from design to program,** designed and documented: the check that warns when a design is ahead of its code, and the recipe agents follow (research-knowledge.md). The agent is its first user: each segment's plain-words description and `hud explain` | |
| 8 | Done 2026-12-19: v0.5.0 | **Build it,** to the plan: `--session` on `set` and `unset`; `render` keeping each session's last update; `print`; the skill (roadmap, phase 6, 6a to 6d) | |

## Where we are

*Updated 2026-12-19, after v0.6.0.* **v0.5.0 shipped the agent
interface; every step is done.** The skill keeps growing with each
release, as views did in v0.6 (views/plan.md, slice 7). What follows is
how it got here.

**Done in step 5:** 1, when the skill joins in (B1); 2, its files; 3, the
commands it needs; 4, this session (B4, B11); 5, installing it (B9); 6,
what it may run; 7, Claude Code's own commands (B10).

**Step 5 is done.** 8, views' and presets' command names, waits for v0.6,
stubbed in the skill until then.

**Step 6, the plan:** [plan.md](plan.md). Round 1, 2026-12-19: choices 1
to 12 agreed one at a time; 13 moved to slice 1; 14, raised by the
maintainer, agreed with no new command. `design.md` marked
provisional after a light skim; ADR-0021 amended with the new commands.
Round 2, the same day: the choices folded into the build, the last update
moved before one-session changes; the build order and the spikes approved
by the maintainer.

**Step 6 is done.** Slice 0, the spikes, done the same day (research.md,
*The spikes*). Slice 1, the pipeline, which is step 7, done the same
day. Slices 2 to 8 built the same day: the last update, one-session changes,
`print`, `explain`, `segments` and the anatomy, the skill's files,
installing it, and `scripts/skill-test`, not yet run. `scripts/skill-test --all`, the long
test, run once the maintainer approved: all ten pass after three fixes
(research.md, *The long test*). Slice 9, the release, v0.5.0, prepared the same day and tagged once the
maintainer approved. Spike S8 said yes the same day, so `print --force-color` is built,
shipping with the next release. The decisions made while building are in
plan.md, *Decided while building*.

**Waiting on the maintainer:**

- Whether a command's output the agent ran, expanded in the chat, shows
  color. If it does, the skill could point there rather than give a
  command to type with `!`. Nothing waits on it.
- Whether vocabulary rows for terms people already know, such as Harness
  (now "Claude Code") and View ("a saved view"), should lead with the term
  itself. A row change, so it goes back for review.

**Loose ends, waiting on the maintainer:**

- The glossary *Segment* wording and the catalog's *Detached HEAD*, from
  the roadmap.

**Answered by the spikes:** `/clear` starts a new session id (S2); no
color in what the agent prints (S3); color in what `!` prints (S8).
**Still unchecked:** whether the heads-up before "everywhere" replaces a
session change comes for free (research.md, *Ideas for later*).

**How the maintainer works in this phase:** one question at a time, with
context and a lean, recorded as it is settled; "commit and next" moves on;
plain words; the glossary's terms with the maintainer.

**Step 3, how it is done,** set by the maintainer on 2026-12-19:

| Part | Status | What |
|---|---|---|
| 3a | In progress: a first part on 2026-12-19, more to come | **The maintainer's brain dump:** how they want the agent to work, in any order and as roughly as they like |
| 3b | Done 2026-12-19: a first draft | **A full first draft,** from the brain dump: the requirements, the dimensions of a change, and a scenario for each area, every open choice marked with a lean (research, C1 to C7) |
| 3c | Done 2026-12-19 | **Review, area by area:** changing, showing, explaining, fitting, looking after. The first few closely; once the agent has learned how the maintainer thinks about it, it drafts the rest with less input |

The agent is designed for the next few releases' features, as if they
exist, each piece marked with the release it needs (research, *Agreed*).

Nothing is built before step 6 is done and the maintainer has approved
the plan.
