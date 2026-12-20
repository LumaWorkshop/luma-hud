# `group.meta_overview` research

What was tried, measured or weighed for this segment group alone: evidence
and options, not the design, which is in its [design](design.md)
(ADR-0020). Research that applies to every segment group belongs in the
`research-*.md` documents in `docs/design/` instead.
**Draft, awaiting the maintainer's review.**

## Catalog rows

None: the view in effect is Luma HUD's own, not the harness's or a tool's.

## Ideas for later

- **Other items about Luma HUD itself,** on the same line: debug mode on,
  so it is not forgotten; a mistake in `config.toml`, pointing to `doctor`.
  From the proposal, P28.

## Agreed

What was agreed for this segment group is in
[views/research.md](../../views/research.md), *The view on the line*, with
what was weighed: the label, its own line, off in every preset, no mark
for presets.

## Names weighed

- The label: `view:`, kept by the maintainer on 2026-12-19, the same word
  as the command, `hud view`. Over `hud:`, which says nothing of what the
  name is, as `hud: balanced` could be a mode or a theme; `hud view:`, nine
  columns of label; and `viewing:`, which reads oddly with many names,
  `viewing: reviewing`, and as what is being looked at, not a saved setup.
- A view loaded for this session only: the label `session:` in place of
  `view:`, `session: minimal`, chosen by the maintainer on 2026-12-19 for
  three more columns rather than ten. Weighed, as a mark after the name:
  `(session)`, exact but ten columns; `(local)`, which already means
  "this project, just for me" in `install --local`; `(temp)`, which says it
  ends soon, though it lasts the session; `(here)`, `(for now)`,
  `(this session)`, `(override)`, `(sess)`, `(s)`, a superscript `ˢ`, and
  others.
- The label beside `session:`: `view:` kept by the maintainer on
  2026-12-19, since it is what is seen nearly always and reads without
  explaining. Weighed for a pair that matches: `hud:`, which says nothing of
  what the name is; `global:`, a programmer's word.
- The segment group: `group.meta_overview`, as the other segment groups
  are named for their facet.

## Open questions

In the design.

## Dead ends

None yet.
