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

## Where we are

*Updated 2026-12-19, before compacting the conversation.* Step 5, the
skill's design, question by question; answers go in research.md,
*Agreed*, and the requirements and scenarios in purpose.md and design.md.

**Done in step 5:** 1, when the skill joins in (B1); 2, its files; 3, the
commands it needs; 4, this session (B4, B11).

**On the table, question 5, installing the skill** (B9), leans not yet
answered by the maintainer:

| # | Question | Lean |
|---|---|---|
| a | Does `hud install` add the skill? | Yes, by default, to `~/.claude/skills/hud/`; the one-line installer runs it; `--no-skill` to opt out. The one real choice |
| b | Where its files come from | Built into the program, written out by `hud install`, so the skill matches the version; built from the repository's `skills/hud/` |
| c | Upgrading | The installer rewrites the skill; `hud doctor` warns on a version mismatch |
| d | The marketplace plugin, `luma-hud@lumaworkshop` | A second way: the skill only, saying how to install the program if `luma-hud` is missing; `hud install` skips its own copy when the plugin is there |
| e | `--project` and `--local` | The skill follows the same scope, in the project's `.claude/skills/` |
| f | `hud uninstall` | Removes the skill it installed, leaves alone one it did not |

**Still to ask in step 5:** 6, what the skill may run without asking
(`allowed-tools`); 7, Claude Code's own commands, such as `/context`: run
or suggest (B10); 8, views and presets, stubbed until v0.6: their
commands' names.

**Loose ends, waiting on the maintainer:**

- *Anatomy* in the glossary (D5): the wording shown, not yet approved by
  name.
- What the agent calls the composite in `vocabulary.md`: "your status
  line" (lean).
- The name of the setting for how long one-session changes are kept:
  `session.keep_for`, default `30d` (lean).
- How `vocabulary.md` is made (d of the skill's files): code generates,
  an agent assembles, a person reviews (lean, the maintainer's idea).
- The glossary *Segment* wording and the catalog's *Detached HEAD*, from
  the roadmap.

**To check when building:** whether `/clear` starts a new session id;
whether Claude Code shows color in what the agent prints; whether the
heads-up before "everywhere" replaces a session change comes for free.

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
