# `group.project_overview` research

What was tried, measured or weighed for this segment group alone: evidence
and options, not the design, which is in its [design](design.md)
(ADR-0020). The case for showing the project at all is in
[research-hud.md](../../research-hud.md), *Project and branch*.

## Catalog rows

| Catalog row | Value | Segment | Why |
|---|---|---|---|
| Project/repository | Low; High with several sessions | `project.folder_name` | Visible nowhere else during a session |
| Launch/project directory | Low | `project.folder_name`, its last part | The source |

## Agreed

| What | Agreed | Weighed |
|---|---|---|
| Where it shows | Always, by default: balanced, with no slash, and detailed, with one; not in minimal. Agreed with the maintainer on 2026-12-19, first as detailed only, then changed the same day | Detailed only, perhaps balanced on auto after the MVP |
| The segment's name | `project.folder_name`, in the project facet. Agreed with the maintainer on 2026-12-19: it says exactly what it shows, and leaves `project.name` free for a real project name later | `project.name`, approved first the same day; `workspace.project_name`, Claude Code's word, not Luma HUD's; `project.folder`, which could read as the full path |
| What it shows | The folder the session started in, `workspace.project_dir`'s last part. Agreed with the maintainer on 2026-12-19: always there, and it tells worktrees apart | The repository's name, `workspace.repo.name`, the same for every clone and worktree and absent outside Git; the repository, else the folder |
| With Git | Two segment groups, joined by a space, `luma-hud main*`, as model and context are. Agreed with the maintainer on 2026-12-19 | The separator between them, `luma-hud \| main*`; one segment group holding both, which could never be apart |
| The slash | Form 1, a space, by default; form 4, a slash after the name, as `project.folder_name.trailing_slash = true`. The name agreed with the maintainer on 2026-12-19, and the slash on in the detailed preset, off by default | `project.folder_name.style`, `"plain"` or `"slash"`, with room for the colon later |
| A long folder name | Cut keeping the end, as a branch with no key is, since the end tells worktrees apart; capped at 24 columns. Agreed with the maintainer on 2026-12-19 | Keeping the start; a cap of 30 |
| No project folder sent | Hide. Agreed with the maintainer on 2026-12-19 | The current folder's name, which may be a subfolder and read as another project |
| On line 2 in detailed | With Git, from line 2, by `starts_from_line` (research-lines.md, *Segment groups placed lower*) | |

## How the project joins the branch

Drawn on 2026-12-19 for the maintainer, on the full line at 120 columns:
balanced, with the project added.

```
 1  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud main* ⇣1⇡2          space (the draft)
 2  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud: main* ⇣1⇡2         colon, space
 3  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud:main* ⇣1⇡2          colon, no space
 4  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud/ main* ⇣1⇡2         slash, space
 5  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud/main* ⇣1⇡2          slash, no space
 6  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud › main* ⇣1⇡2        chevron
 7  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud · main* ⇣1⇡2        middle dot
 8  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud | main* ⇣1⇡2        separator
 9  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud (main*) ⇣1⇡2        branch in parentheses
10  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud@main* ⇣1⇡2          at
11  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud on main* ⇣1⇡2       the word "on"
12  Opus 4.5 (high) ▓▓▓░░░░░ 168K/400K | 5h 37% | luma-hud git:main* ⇣1⇡2      Git's text label
```

| # | Form | Reads as | Watch out for |
|---|---|---|---|
| 1 | Space | Two words side by side | Nothing ties them; which is the project may be unclear |
| 2 | Colon, space | "Project: branch", a label and its value | Common in prompts |
| 3 | Colon, no space | One token | Looks like `host:path` or `image:tag` |
| 4 | Slash, space | A folder, then the branch | The slash says folder at once; the space keeps the two apart |
| 5 | Slash, no space | One branch name | Reads as a branch called `luma-hud/main`, since branch names use `/` |
| 6 | Chevron | A breadcrumb | `›` may draw oddly in some fonts |
| 7 | Middle dot | Two items | Close to the separator, easily confused with it |
| 8 | Separator | Two segment groups | Three more columns; weighed before, as option B |
| 9 | Branch in parentheses | Like Git's own prompt, `(main)` | Parentheses already mean `(high)` and `(detached)` on the line |
| 10 | At | `luma-hud@main` | Reads like a package version or an email |
| 11 | The word "on" | Plain English | Two more columns; the line uses no such words elsewhere |
| 12 | Git's text label | The project, then a labelled branch | Leans on `git.label`, off by default |

Agreed with the maintainer on 2026-12-19: 1 and 4 are the best. 1, the
space, by default; 4, the slash with a space, as a setting, off by
default. 4 says folder with no label, and the space keeps it from reading
as a branch name. 5 avoided: it reads as one branch name.

## Ideas for later

- **`project.repo_name`,** `LumaWorkshop/luma-hud`, off by default.

## Names weighed

See *Agreed*.

## Open questions

See the design's.

## Dead ends

None yet.
