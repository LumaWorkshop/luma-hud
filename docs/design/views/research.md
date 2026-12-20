# Views and presets: research

What was asked, weighed and agreed for views and presets (v0.6, phase 7).
Evidence and options, not the design. The steps are in [work.md](work.md).

## Open questions

| # | Status | Question | Notes |
|---|---|---|---|
| V1 | Agreed 2026-12-19 | **The commands' names** | See *Agreed* |
| V2 | Agreed 2026-12-19 | **What a preset is** | See *Agreed* |
| V3 | Open | **The setting that makes the agent ask before unsaved changes are lost,** and its name | ADR-0018: unsaved changes are lost by default, and the agent says so, naming the setting |
| V4 | Open | **Whether Luma HUD ships views of its own** (proposal, P27) | Presets are now views built into Luma HUD, which may answer it |
| V5 | Open | **What a view file holds, and where** | ADR-0018 lists what a view is; ADR-0008 says where things live |
| V6 | Open | **Each view's own line max** | Agreed in the agent interface (AR34, *Two levels of line max*); ADR-0018 says the opposite, to amend |
| V7 | Open | **The starting point:** a setting, and its name | Such as `hud set view.starting_point balanced` |
| V8 | Open | **The view in use per session, and unsaved changes** | ADR-0018: recorded per session; the list marks it, and marks it changed |
| V9 | Open | **The *meta* facet:** the view in use, and whether it has unsaved changes | A segment group, mocked up before it is built (ADR-0020) |

## Agreed

| What | Agreed | Weighed |
|---|---|---|
| The commands | `hud view list`, `hud view load <name>`, `hud view save <name>`, `hud view delete <name>`; bare `hud view` prints its help. One command, in the help's YOUR STATUS LINE group. The maintainer's own plan, agreed on 2026-12-19 | Verbs at the top, `hud views`, `hud load`, `hud save`, which needed a fifth help group; `hud preset apply` beside `hud view`, two verbs for one act, agreed against when applying a preset moved to v0.6 |
| What a preset is | A view built into Luma HUD, minimal, balanced and detailed: it can't be changed or deleted. A person's view with the same name takes its place: a name means their view when they have one, otherwise the preset, and `preset:<name>` always loads the preset. Deleting a person's view with a preset's name brings the preset back. A new preset whose name someone already uses for a view needs no migration: theirs keeps the name. Agreed with the maintainer on 2026-12-19; glossary *Preset* and *View*, and ADR-0018, changed with their approval the same day | Presets reserved, never a view's name, which would need views migrated when a new preset took a name in use; presets beside views and not views, as ADR-0018 first had it; renaming presets *built-ins*, which reads oddly as a noun, is longer to type as a prefix, and renames much; keeping preset, defined as a built-in view |
| How the list shows them | One name per line, presets marked: `balanced (preset)`. A preset whose name a person's view has taken is left out; `hud view list --all` also lists it, as `preset:<name> (preset)`. Agreed with the maintainer on 2026-12-19 | Always listing the preset a view has taken the place of, which is noise most of the time; `--include-originals`, exact but long, and needing a new word; `--include-hidden`, suggesting hidden views; `--all` chosen as the word people try first, as in `ls -a` and `docker ps --all` |
| The design's home | `docs/design/views/`, the old slim and full views archived to `views/archived/` on 2026-12-19, before phase 8 as planned, with the maintainer | `views-and-presets/`, needed only while presets were not views; `saved-views/` |

## Dead ends

None yet.
