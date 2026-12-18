# `group.git_overview` research

What was weighed for this segment group: evidence and options, not the
design, which goes in its mockup (ADR-0020).

## Candidate marks

**Recorded by the maintainer on 2026-12-18** as options for this group: the
marks common in shell prompts, each a possible segment, off by default
unless its mockup decides otherwise. Which to offer, and in what form, is
decided in the mockup (proposal, P15). Each needs checking against R4: no
special font, so glyphs such as `⇡` may need a plain form.

| Mark | Means | Seen in |
|---|---|---|
| `*` | Any uncommitted change | Git's own prompt script, VS Code |
| `+123 -234` | Lines added and removed | Many prompts |
| `+` / `!` / `?` | Staged / modified / untracked | Starship |
| `+2 ~3 -1` | Files added / modified / deleted | posh-git |
| `$` | Stashes | Starship |
| `=` | Conflicts | Starship |
| `⇡2 ⇣1` | Commits ahead / behind upstream | Starship, Powerlevel10k |

Notes from the catalog review, 2026-12-18:

- **Ahead and behind** are only as fresh as the last fetch, and Luma HUD
  never fetches (R10). "Ahead" counts the person's own commits, so it is
  always accurate; "behind" may be stale.
- **`*` already prompts the decision** that there are changes; the counts
  and line totals add size, which matters before a commit, a new task or a
  handover.

## Dead ends

None yet.
