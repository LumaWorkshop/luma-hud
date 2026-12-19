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
| 5 | Next | **Design the skill,** with many questions to the maintainer | A5 |
| 6 | | **Make a plan,** then review and iterate on it several times | A6 |
| 7 | | **The pipeline from design to program,** designed and documented: the check that warns when a design is ahead of its code, and the recipe agents follow (research-knowledge.md). The agent is its first user: each segment's plain-words description and `print --why` | |
| 8 | | **Build it,** to the plan: `--session` on `set` and `unset`; `render` keeping each session's last update; `print`; the skill (roadmap, phase 6, 6a to 6d) | |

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
