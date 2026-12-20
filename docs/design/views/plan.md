# Views and presets: plan

How v0.6 is built: what ships, in what order, how each piece is checked,
and the choices the plan still needs. Step 3 of [work.md](work.md). What
is agreed is in [research.md](research.md); the agent's side in the agent
interface (AR19 to AR22, AR34, AR39).

**First draft, 2026-12-19, for review.** Nothing is built until the
maintainer approves the plan. Every open choice is in *Choices*, with a
lean.

## What v0.6 ships

| Piece | What a person gets | From |
|---|---|---|
| `hud view` | `list` (`--all`), `load` (`--session`, `preset:<name>`), `save`, `delete` | V1, V2 |
| Presets as views | minimal, balanced and detailed, built in, followed until a person saves their own over one | V2, V4 |
| The view in effect | `view.active`, `balanced` by default; a view gone falls back to balanced, with a `doctor` warning | V7, V8 |
| Unsaved changes | Marked in `view list` and on the line; `view.unsaved_changes`, `discard` or `ask` | V3, V8 |
| A view's own line max | `layout.line_max`, optional | V6 |
| `starts_new_line` | A segment group always starting a line of its own; a setting per group | research-lines.md |
| The *meta* facet | `view: reviewing*`, `session: minimal`; off in every preset | [meta_overview](../segment-groups/meta_overview/design.md) |
| The skill | Views and presets in conversation: saving after a change, saving over a preset, loading, the two line maxes | AR19 to AR22, AR34, AR39 |

**Not in v0.6:** display choices, such as color schemes and the gauge's
cells (v0.7); pace with memory (v0.8).

## Build order

Each slice lands on `main` on its own, after `scripts/check`. A slice
that touches `render` is measured against R7.

| # | Slice | What is built | How it is checked |
|---|---|---|---|
| 1 | **`starts_new_line`** | The segment group property and its setting, `group.<name>.starts_new_line`; fitting places such a group on a fresh line after the lines before it | Go tests: on one line, two lines and three; with backfill on elsewhere |
| 2 | **Presets as data** | minimal and detailed from their designs, as views in code; balanced as the defaults, as today; each preset's design version recorded, as segment groups' are | Each preset's mockup a test, drawn from the preset by name; `tools/designcheck` covers presets |
| 3 | **The view layer** | Settings resolved as defaults, then the view in effect (a preset, or `views/<name>.toml`), then `config.toml`, then the session's own file; `view.active`; a view gone falling back to balanced; `layout.line_max` used in place of the preferred line max when set | Go tests: a preset followed, so a change to it reaches the line; a person's view taking a preset's place; `preset:<name>`; a missing view; a session's own view; R7 measured |
| 4 | **Unsaved changes** | Which keys a view holds (*Choices*, 1); a view key set in `config.toml` or the session's file that differs from the view is an unsaved change | Go tests: a change marks the view changed; loading clears it; saving clears it |
| 5 | **`hud view`** | `list` and `--all`; `load`, with `--session` and `--discard`, asking when `view.unsaved_changes = ask`; `save`, writing `views/<name>.toml` with `[luma-hud] version`, asking before taking a preset's place or saving over another view; `delete`, refusing presets | Go tests per command, in a throwaway home, as `set` and `install` have |
| 6 | **The *meta* facet** | `group.meta_overview`: `meta.view_label`, `meta.view`, `meta.view_unsaved`, with `starts_new_line` on; off by default | Every variant of its provisional design a test; `doctor` warns on a view gone |
| 7 | **The skill** | Views in `SKILL.md`, `style.md` and `examples.md`, replacing the v0.6 stubs: offering to save after a change, what a view is the first time, saving over a preset or another view, loading, the menu of views and presets, the two line maxes (AR39) | The free checks in `scripts/check`; new scenarios in `scripts/skill-test` |
| 8 | **The skill tried** | `scripts/skill-test -all`, once the maintainer approves | Outcomes checked by the script, transcripts read by the maintainer |
| 9 | **Release v0.6.0** | README, `setup.md`, the roadmap, the release plan; the presets' designs marked implemented; asked before tagging | The release check on five platforms |

The order builds what everything reads first, the property and the
presets (1, 2), then the layering and the commands (3 to 5), then what
shows it and talks about it (6, 7).

## Spikes

None needed: everything v0.6 reads is Luma HUD's own, and the agent's
side was tried in v0.5.

## Choices

| # | Status | Choice | Lean | Weighed |
|---|---|---|---|---|
| 1 | Open, lean | **Which keys a view holds** | ADR-0018's: each segment's settings, `show`, `show_when`, `color_when`, `color_unless_shown` and its thresholds; facets off, `<facet>.disabled`; the segment groups' layout, `starts_from_line` and `starts_new_line`; and `layout.line_max`. Not: the separator, the color scheme, the gauge's cells, the preferred line max, `log.*`, `debug.*`, `session.*`, `view.*`, nor per-model settings, `models.*`, which are about models, not the task | Per-model settings in views |
| 2 | Open, lean | **What `view save` writes** | Every key a view holds, as in effect, so a saved view is the person's own and a release never changes it, as agreed for a preset saved over; the version table says which release wrote it, for migrating | Only what differs from the defaults: smaller files, but a release changing a default would change every saved view |
| 3 | Open, lean | **Deleting the view in effect** | Allowed: `view.active` then names nothing, so the preset of that name, if any, else balanced, is in effect, and the command says which | Refusing, until another is loaded |
| 4 | Open, lean | **What a view's name may be** | Lowercase letters, digits and hyphens, starting with a letter, at most 32 characters; never starting `preset:` | Any text, which makes file names and the line unpredictable |
| 5 | Open, lean | **Presets kept as data, with design versions** | In code, from their designs, each with the version it draws; `tools/designcheck` warns when a preset's design is ahead, as for segment groups | Preset files shipped beside the program |
| 6 | Open, lean | **One release** | v0.6.0, once the skill works end to end, as v0.5 was | Commands first, skill later |
| 7 | Open, lean | **The skill's new scenarios for `skill-test`** | Saving after a change; saving over a preset, which asks; loading a view for now; "make it the preset again"; a view past the everywhere max | |
