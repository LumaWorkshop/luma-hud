# Views and presets: research

What was asked, weighed and agreed for views and presets (v0.6, phase 7).
Evidence and options, not the design. The steps are in [work.md](work.md).

## Open questions

| # | Status | Question | Notes |
|---|---|---|---|
| V1 | Agreed 2026-12-19 | **The commands' names** | See *Agreed* |
| V2 | Agreed 2026-12-19 | **What a preset is** | See *Agreed* |
| V3 | Agreed 2026-12-19 | **The setting that makes the agent ask before unsaved changes are lost,** and its name | See *Agreed* |
| V4 | Agreed 2026-12-19 | **Whether Luma HUD ships views of its own** (proposal, P27) | See *Agreed* |
| V5 | Agreed 2026-12-19, where and in what form | **What a view file holds, and where** | `~/.config/luma/luma-hud/views/<name>.toml`, one file per view, in `config.toml`'s own keys, holding what ADR-0018 says a view is. Saved views are choices a person made, so they live with the settings (ADR-0008). Each records the version of Luma HUD that wrote it, so a later version can migrate it: a `[luma-hud]` table, `version = "v0.6.0"`, `dev` from a clone's build, which the reader skips, so it never meets a setting's key. Raised by the maintainer the same day. Agreed with the maintainer; weighed: a comment line, which a hand edit can lose; `written_by = "luma-hud v0.6.0"` under `[file]`, saying luma-hud twice |
| V6 | Open | **Each view's own line max** | Agreed in the agent interface (AR34, *Two levels of line max*); ADR-0018 says the opposite, to amend |
| V7 | Open | **The starting point:** a setting, and its name | Such as `hud set view.starting_point balanced` |
| V8 | Agreed 2026-12-19, the model; the setting's name open | **The view in use, and unsaved changes** | See *Agreed*, *How a view is used* |
| V9 | Open | **The *meta* facet:** the view in use, and whether it has unsaved changes | A segment group, mocked up before it is built (ADR-0020) |

## Agreed

| What | Agreed | Weighed |
|---|---|---|
| The commands | `hud view list`, `hud view load <name>`, `hud view save <name>`, `hud view delete <name>`; bare `hud view` prints its help. One command, in the help's YOUR STATUS LINE group. The maintainer's own plan, agreed on 2026-12-19 | Verbs at the top, `hud views`, `hud load`, `hud save`, which needed a fifth help group; `hud preset apply` beside `hud view`, two verbs for one act, agreed against when applying a preset moved to v0.6 |
| What a preset is | A view built into Luma HUD, minimal, balanced and detailed: it can't be changed or deleted. A person's view with the same name takes its place: a name means their view when they have one, otherwise the preset, and `preset:<name>` always loads the preset. Deleting a person's view with a preset's name brings the preset back. A new preset whose name someone already uses for a view needs no migration: theirs keeps the name. Agreed with the maintainer on 2026-12-19; glossary *Preset* and *View*, and ADR-0018, changed with their approval the same day | Presets reserved, never a view's name, which would need views migrated when a new preset took a name in use; presets beside views and not views, as ADR-0018 first had it; renaming presets *built-ins*, which reads oddly as a noun, is longer to type as a prefix, and renames much; keeping preset, defined as a built-in view |
| How the list shows them | One name per line, presets marked: `balanced (preset)`. A preset whose name a person's view has taken is left out; `hud view list --all` also lists it, as `preset:<name> (preset)`. Agreed with the maintainer on 2026-12-19 | Always listing the preset a view has taken the place of, which is noise most of the time; `--include-originals`, exact but long, and needing a new word; `--include-hidden`, suggesting hidden views; `--all` chosen as the word people try first, as in `ls -a` and `docker ps --all` |
| Unsaved changes on loading another view | `view.unsaved_changes`: `discard` by default, as ADR-0018 has it, the agent saying once, when it happens, what was lost and how to be asked first; `ask`, the agent asking first: save to the view in use, save as a new view, discard, or cancel. Typed by hand with `ask`, `hud view load` stops and says so, `--discard` to go ahead. A choice, not true or false, leaving room for a third value, such as saving on its own. Agreed with the maintainer on 2026-12-19 | `view.ask_before_discarding`, true or false, which cannot grow a third choice; `view.confirm_load`, saying when, not what it protects |
| What Luma HUD ships, and following a preset | Only presets; every other view is the person's (P27, answered). A preset loaded and not saved over is followed: its settings are not copied, so a release that changes `balanced` changes the line of anyone on it, and the release notes say when a preset changes. Changes on top of it are unsaved changes, as on any view. Saving them as the preset's name asks first: take the preset's place with your own `balanced`, or save under another name. Once saved as `balanced`, it is the person's own, and releases no longer change it. "Make it the preset again" deletes the person's view of that name, and the preset is followed again. Agreed with the maintainer on 2026-12-19 | Copying a preset's settings on loading, so a release changes nothing until it is loaded again: the person would miss each release's improvements |
| How a view is used | Layers, lowest first: the defaults; **the view in use**, a view's file or a preset followed, named by a setting, such as `view.in_use = "reviewing"`; `config.toml`, holding the changes since, which are the view's unsaved changes, and settings no view holds, such as the separator; this session's file, as now, a view loaded for this session only included. Loading a view sets the setting and clears the view's keys changed in `config.toml`, asking first when `view.unsaved_changes` is `ask`. Saving writes the view and those changes to `views/<name>.toml` and clears them from `config.toml`. So `settings`, `print --with view.in_use=…` to preview a view, and one-session views need nothing new; which keys a view holds follows ADR-0018. Agreed with the maintainer on 2026-12-19 | |
| The design's home | `docs/design/views/`, the old slim and full views archived to `views/archived/` on 2026-12-19, before phase 8 as planned, with the maintainer | `views-and-presets/`, needed only while presets were not views; `saved-views/` |

## Dead ends

None yet.
