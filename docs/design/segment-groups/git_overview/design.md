---
type: design
group: group.git_overview
version: 4
status: provisional
implemented: v0.4.2
date: 2026-12-19
---

# `group.git_overview`

Why it exists, and what it must do, is in [purpose.md](purpose.md).

## Standard look

```
main
```

## Variants

**With the label**

```
 main* ⇣1⇡2
⎇ main* ⇣1⇡2
git:main* ⇣1⇡2
```

`git.label` set to always: a label before the name, for someone to whom
`main` alone means nothing. Off by default. In order of preference: the
Nerd Font branch glyph, `nf-dev-git_branch`; then `⎇`; then `git:`, with
no space. Luma HUD cannot tell which font draws the line, so the agent
chooses when it turns the label on: it asks whether the font is a Nerd
Font, or shows the glyph and asks whether it drew, and sets
`git.label.style` (proposal, G12).

**Uncommitted changes**

```
main*
```

`*` when the working tree has changes, staged, modified or untracked, as
Git's own prompt script and VS Code show it. Attached, with no space.

**Ahead and behind upstream**

```
main* ⇣1⇡2
main* ⇡2
main ⇣1
```

Commits behind upstream, then ahead, each shown only above zero, behind
first, with no space between them; the indicator alone is amber by
default once over its threshold, here `⇣` over 0, and the count plain: one behind and two ahead; two ahead,
not yet pushed; one behind, after a fetch. Even with upstream, or with no
upstream, neither shows. Ahead counts the person's own commits, so it is
always fresh; behind is only as fresh as the last fetch, since Luma HUD
never fetches (R10). The arrows are `⇣⇡`, pending a check in real
terminals, with `▾▴` if they fail (research).

**Git too slow for the mark**

```
main?
```

The branch name comes from a file and is never late. Whether the tree has
changes needs `git status`, which can take seconds in a huge repository;
when it misses the deadline, the mark is unknown. Showing nothing would
claim the tree is clean, so `?` says it was not checked.

**Detached HEAD**

```
v0.1.5 (detached)
a1b2c3d (detached)
```

No branch is checked out: the tag that points here, or the short commit
when none does, then `(detached)`, so a tag is never taken for a branch of
the same name.

**A long branch, shrunk**

```
…aude/fix-render-deadline-a1b2c3d4e5*
```

`claude/fix-render-deadline-a1b2c3d4e5*`, 38 columns, in 37 columns of
room: with no ticket key, the end is kept, so the suffix that tells
parallel agents apart survives, and the `*` with it (SGR20); the start,
the same on many branches, goes first.

**A long branch with a ticket key, shrunk**

```
…LUMA-1234…adapt-to-narrow-terminals*
```

`feature/LUMA-1234-make-the-gauge-adapt-to-narrow-terminals`: the key
first, then as much of the end as fits; `feature/` only once the key and
the whole end fit. More room only ever keeps more of the end.

**Very little room**

```
…LUMA-1234…inals*
```

17 columns of room: the key still survives, behind a leading `…`. With
fewer than 8 columns for the name, the cut stops there: the segment group
is printed whole on a line of its own, for the terminal to deal with,
never hidden.

**Detached, little room**

```
v0.1.5
```

`(detached)` drops first when the room is short; the name stays.

**Falling to the next line**

```
Opus 4.5 (high) ▓▓▓░░░░░ 42% 168K/400K | 5h 37%
…LUMA-1234…ake-the-gauge-adapt-to-narrow-terminals*
```

With a preferred line max of two or more, a branch too long for the first
line falls whole to the next, before anything shrinks (R38), at its cap of
50 columns; it shrinks further only at the line max, or when wider than
the whole terminal.

**Outside a repository**

```

```

Git does not apply, so the segment group hides, holding no space (R6).

**Longest likely**

```
…LUMA-1234…ake-the-gauge-adapt-to-narrow-terminals*
```

The name at the cap, 50 columns, the key then the end, however wide the terminal, then `*`:
51 in all.

## Explainer

- **Eight segments:** a label, off by default; the branch, its change mark and `(detached)`, as
  v0.2 draws them; and commits behind and ahead of upstream, new, each an indicator and a
  count. Each
  other mark is an option for later (research, *Candidate marks*).
- **Behind and ahead are apart,** since each shows only above zero, they
  mostly come apart, and they ask different actions, pull and push. Each
  is an indicator and a count, two segments, so color can reach the
  indicator alone, the smallest thing (principle 3), or the count, or both,
  as a person chooses, as with context's gauge and percent.
- **No label by default:** `git.label` is there to turn on, before the
  branch, never by default; R4 keeps a special glyph out of the default
  line.
- **The mark is attached,** `main*`, so it reads as part of the name.
- **The cut keeps the key, then the end, then the start:** the first
  ticket key whole; then the end, which tells parallel agents' branches
  apart; the start, such as `feature/`, the same on many branches, only
  once both fit. With no key, the end. Chosen by the maintainer on
  2026-12-18 over v0.3's middle cut, which kept the start and could keep
  less of the end with more room (research, *Truncating long branch
  names*).
- **Last in the line's order,** so a long name only ever moves itself.
- **The branch is plain:** it is not a problem in itself. Behind and ahead
  turn amber past their thresholds: a stale base, or work piling up
  unpushed.

## Logic

**Segments**

| Segment | Facet | Text | Default | Hides when it doesn't apply | When unknown |
|---|---|---|---|---|---|
| `git.label` | Git | By `git.label.style`: `nerd`, the Nerd Font branch glyph; `symbol`, `⎇`; `text`, `git:` | Never | Outside a Git repository | Hides, with the group |
| `git.branch` | Git | The branch name; on a detached HEAD, the tag pointing here, else the short commit | Always | Outside a Git repository | Hides, with the group: no branch to show |
| `git.dirty` | Git | `*` with changes; nothing with a clean tree | Always | Outside a repository | Shows `?` when `git status` missed the deadline: a clean tree would be a false claim |
| `git.detached` | Git | `(detached)` on a detached HEAD | Always | On a branch | Hides |
| `git.commits_behind_indicator` | Git | `⇣`, before the count | Always, with its count | As its count | Hides, with its count |
| `git.commits_behind` | Git | `1`: commits on upstream not in the branch, as of the last fetch | Always, shown above zero | No upstream, or none behind | Hides: Git is read within a deadline, and a count is cheap |
| `git.commits_ahead_indicator` | Git | `⇡`, before the count | Always, with its count | As its count | Hides, with its count |
| `git.commits_ahead` | Git | `2`: commits in the branch not on upstream | Always, shown above zero | No upstream, or none ahead | Hides, as behind |

**Conditions**

| Segment | Condition | Name | Tag | Ticked by default | True when |
|---|---|---|---|---|---|
| `git.commits_behind` | Behind past the threshold | `over_threshold` | warn | Yes | More than `git.commits_behind.threshold` commits behind |
| `git.commits_ahead` | Ahead past the threshold | `over_threshold` | warn | Yes | More than `git.commits_ahead.threshold` commits ahead |

Each indicator takes its count's condition, as context's segments share
theirs: one threshold says when, for both.

Behind and ahead are colored by default once past their thresholds, amber;
the branch, its mark, `(detached)` and the label are never colored by
default. A branch shown only when relevant, such as "when not the
main branch" or "when changes are uncommitted", is for later (research).

**Style rules**

| Segment | Class | Emphasis | When |
|---|---|---|---|
| `git.commits_behind_indicator`, `git.commits_behind`, each whose `color_when` lists `warn` | `git.commits_behind.color_as`: `warn`, amber, by urgency; or `removed`, red, like a diff | | Behind past the threshold |
| `git.commits_ahead_indicator`, `git.commits_ahead`, each whose `color_when` lists `warn` | `git.commits_ahead.color_as`: `warn`, amber; or `added`, green | | Ahead past the threshold |

Otherwise plain. `color_as` picks which
class applies, never a color (R47): urgency, a stale base or unpushed
work; or direction, as a diff shows it.

**Join rules**

| Between | Joined by | When |
|---|---|---|
| `git.label`, `git.branch` | A space, `⎇ main`; nothing after `git:`, `git:main` | When both show |
| `git.branch`, `git.dirty` | Nothing: `main*` | When both show |
| `git.branch` or `git.dirty`, `git.detached` | A space | When both show |
| What comes before, `git.commits_behind_indicator` or `git.commits_ahead_indicator` | A space | The first that shows |
| Each indicator and its count; `git.commits_behind` and `git.commits_ahead_indicator` | Nothing: `⇣1⇡2` | When both show |

**Placement**

| | |
|---|---|
| Priority | After usage's or cost's segment group, last |
| `no_separator_after` | `[group.project_overview]`: after the project, a space, `luma-hud main*`; after anything else, the separator |
| Backfill | Enabled: it reads alone, so moving up loses nothing |

A segment group takes no settings about what shows or how it looks; a
person controls those through its segments. Where it sits on the lines is
layout, which can be moved (P41).

**Shrinking**

Only when falling to the next line would pass the preferred line max, or
the group is wider than the whole terminal (R38, P29):

1. `git.detached` drops first, then `git.label`.
2. `git.branch` is cut to the room left, keeping the first Jira-style key
   whole, then the end, then the start; with no key, the end. The room is
   `COLUMNS` less the four columns Claude Code keeps, less what comes
   before on the line; never more than `git.branch.max_length`.
3. `git.dirty`, the indicators and the counts are never
   cut.
4. With fewer than 8 columns for the name, it is not cut: the segment
   group is printed whole on a line of its own, for the terminal to deal
   with. Nothing is hidden because it does not fit (R40).

Without `COLUMNS`, 80 columns are assumed.

**Settings read**

| Setting | Default |
|---|---|
| `git.branch.max_length` | 50 columns, the most the name takes however wide the terminal; v0.3's `branch.cap` |
| `git.commits_behind_indicator.color_when`, `git.commits_ahead_indicator.color_when` | `["warn"]`: the indicator alone is amber past the threshold |
| `git.commits_behind.color_when`, `git.commits_ahead.color_when` | `[]`: the count stays plain unless asked |
| `color_when` of its other segments | `[]`: never colored |
| `git.commits_behind.color_as` | `"warn"`; or `"removed"` |
| `git.commits_behind.threshold` | 0: colored when over 0, any commit behind, since a stale base is worth knowing at once |
| `git.commits_ahead.color_as` | `"warn"`; or `"added"` |
| `git.label.style` | `"nerd"`; or `"symbol"`, `⎇`, or `"text"`, `git:`; set by the agent when it turns the label on |
| `git.commits_ahead.threshold` | 5: colored when over 5 unpushed commits, so ordinary work stays plain |

**Width**

| Variant | Columns |
|---|---|
| Standard look | 4 |
| Uncommitted changes, Git too slow | 5 |
| Ahead and behind upstream | 10, 8, 7 |
| With the label | 12, 12, 14 |
| Detached HEAD | 17, 18 |
| A long branch, shrunk | 37 |
| A long branch with a ticket key, shrunk | 37 |
| Very little room | 17 |
| Detached, little room | 6 |
| Outside a repository | 0 |
| Longest likely | 51 |

## Open questions

None.
