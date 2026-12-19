# `group.git_overview` changelog

Each version of the segment group's design, newest first: what changed and
why, and the commit holding the version before. Dates are when the version
was written; a status change gets its own line.

## Provisional, 2026-12-19

- Moved to `provisional` by the maintainer.

## v4, 2026-12-19

- Follows the project's segment group with a space, `luma-hud main*`,
  not the separator: `no_separator_after` lists `group.project_overview`
  (project design). No other change. The version before is in this
  file's history at v3.

## v3, 2026-12-18

- The branch is cut keeping the key, then the end, then the start; with no
  key, the end. Chosen by the maintainer: the key matters most, and the
  end tells branches apart better than a start such as `feature/`. v0.3's middle cut kept the start, and at some widths
  kept less of the end with more room: `…LUMA-1234…rminals*` in 19
  columns, `feature/LUMA-1234…s*` in 20. Four variants change: *A long
  branch, shrunk*, *with a ticket key*, *Falling to the next line* and
  *Longest likely*. The version before is in this file's history at v2.

## v2, 2026-12-18

- Below 8 columns for the name, the segment group is printed whole for the
  terminal to deal with, instead of hiding: the maintainer's rule that
  nothing is hidden because it does not fit. The same holds for every
  segment group that fits nowhere, even shrunk. The version before is in
  `d1d151c`.

## v1, corrected, 2026-12-18

- The label, the mark and `(detached)` show only with the branch, so
  `git.branch.show = "never"` no longer leaves a lone `*`. Found in
  testing; the design's join rules already assumed it.

- Two variants corrected to the design's own rules, found when the
  variants became tests. *Falling to the next line* showed the branch
  whole at 58 columns, past its cap of 50, which applies however wide the
  terminal; it now falls at its cap. *Longest likely* showed the cut moved
  to just after the ticket key, which the design does only when the middle
  cut would split the key; at 50 columns it does not, so the middle cut
  stands: `feature/LUMA-1234-make-t…adapt-to-narrow-terminals*`. No change
  to the look or the logic.

## Provisional, 2026-12-18

- Moved to `provisional` by the maintainer: agreed enough to build and
  try in v0.4.

## v1, 2026-12-18

- First version: what v0.2 shows, the branch with `*`, `?` and
  `(detached)`, as three segments, `git.branch`, `git.dirty` and
  `git.detached`, with the branch's middle cut as the group's shrinking;
  and commits behind and ahead of upstream, new, each an indicator and a
  count: `git.commits_behind_indicator`, `git.commits_behind`, `git.commits_ahead_indicator`
  and `git.commits_ahead`; and `git.label`, before the branch, off by
  default.
