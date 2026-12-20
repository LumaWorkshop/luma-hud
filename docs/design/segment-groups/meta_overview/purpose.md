# `group.meta_overview` purpose

Which view the status line is on, and whether it has changed since it was
loaded or saved, for someone who switches between views.

Why this segment group exists and what it must do. How it looks and
works is in [design.md](design.md).

## Requirements

| ID | Requirement | Check |
|---|---|---|
| SGR22 | The view in effect is shown by name, with a mark once it has unsaved changes, so a person knows which view they are on and that saving would change it. Agreed with the maintainer on 2026-12-18 (proposal, P28). | After `hud view load reviewing`, it reads `view: reviewing`; after a change, `view: reviewing*`; after saving, `view: reviewing` again. |
| SGR23 | Off in every preset: it is for whoever turns it on. Turned on, it starts a line of its own, after everything else, so it never moves as the other lines change. Stated by the maintainer on 2026-12-19. | No preset shows it; turned on with a one-line status line, it is line 2, and with two lines, line 3. |

## Problems it solves

- "Which view am I on right now?", after switching views, or in a session
  opened later.
- "Did I change this view? Will saving overwrite something?"

## Goals

- The view's name, as `hud view list` names it, and a mark for unsaved
  changes, the smallest that says it.
- Steady: on a line of its own, never moving (R46).
- About Luma HUD itself, kept apart from the items about the work.

## Non-goals

- Saying whether the view is a preset: the name is enough on the line,
  and `hud view list` marks presets.
- What changed: the agent and `hud settings` say that.
- Color: an unsaved change is never a problem in itself.
