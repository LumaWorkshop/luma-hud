# Views, archived

**Archived on 2026-12-19,** before v0.6, with the maintainer: the slim
and full views of v0.1 to v0.3, superseded by segment groups and presets
(ADR-0017, ADR-0018, ADR-0020). Kept as history. Views as v0.6 makes them,
saved settings, are designed in [the folder above](../).

Every view is mocked up here before it is implemented (ADR-0011). Each view
has its own folder, with its goals, its mockups, its changelog and its own
research. The code implements the accepted mockup.

## A view's folder

```
views/
  _template/            copy this to start a view
  slim.core/
    README.md           the view's landing page: goals, non-goals, current mockup, status
    mockup.md           the standard look, every variant, the logic
    CHANGELOG.md        each version: what changed and why, newest first
    research.md         what was tried or weighed for this view alone
```

- **The folder is named for the view**, in full: `slim.core/`,
  `full.git/`.
- **`next`, `prev` and `default` are reserved** and never name a view: the
  commands `hud full next` and `hud slim default` use them
  ([research-cli.md](../../research-cli.md)).
- **The README says what the view is for**: the problems it solves, its
  goals, and its non-goals: what it deliberately does not attempt. Every mockup is judged against it.
- **A new version is an edit to the mockup**, its version raised and its
  status set back to `proposed`. The changelog says what changed and why,
  and names the commit that holds the version before, so it is one
  `git show` away. One file means one place to fix, and a diff that shows
  exactly what changed.
- **Start from [_template/](_template/).** Every section is filled, or says
  "None".
- **Research for one view goes in its folder**; research for every view
  stays in the `research-*.md` documents in `docs/design/`.
- **Research flows both ways with the catalog.** A view's `research.md`
  lists the [catalog](../../agent-session-data-catalog.md) rows it considered,
  with their ratings. Whichever is newer and better founded updates the
  other: research on a view sets or corrects a catalog rating, and a
  catalog rating set elsewhere updates the view's research. Each change
  cites its source and date.

## What a mockup must do

Agreed with the maintainer on 2026-12-17. The balance: specific enough that
the view is built right the first time, light enough to keep up.

| # | Requirement | Why |
|---|---|---|
| 1 | **The standard look comes first**, plain, exactly as printed. | It is what the maintainer approves by eye. Everything else is secondary. |
| 2 | **Every variant that looks different is shown**, one example per kind, not one per value. A new variant is needed only when the text, the shape or the style changes. | "Every scenario" has no end otherwise. Warn at 84% stands for warn at 71%. |
| 3 | **Each variant is a short entry**: its line, then a sentence or two of prose saying when it happens and what is styled. | Readable at a glance, with no notation to learn and nothing to collide with the line. |
| 4 | **The logic is stated once, precisely**, in one section: what each segment part shows, when it hides, which style class applies under which condition, and which settings it reads, with their defaults. | The prose stays human; the precision lives in one place to build from. Numbers belong to settings, so changing a threshold never makes a mockup wrong. |
| 5 | **Each variant becomes a test** once code exists: a fixture harness snapshot in, the variant's line out. | This is what stops the wrong thing being built: a mismatch fails a test instead of reaching the maintainer, and the mockup cannot drift from the code. |
| 6 | **Cheap to maintain**: Markdown prose and code blocks only. | A chore will not be kept up. |

A variant entry:

> **Compaction close**
> ```
> Opus 4.5 (high) ▓▓▓▓▓▓▓░ 93% | 5h 37%
> ```
> Fewer than 40K tokens remain before compaction, by default, so the
> percent is `critical`. The gauge stays plain.

**Conditions** in the logic section are short expressions over normalized
snapshot fields and setting paths, in the names the code will use, such as
`context.used >= context.thresholds.error`. They are documentation, not
code: comparisons, `is unknown`, `is absent`, `and`, `or` and `not` cover
what is needed so far. Where several rules match, the later one wins.

**Color cannot show in Markdown.** Seeing how a style looks is a separate
step, in a real terminal.

**Dropped on 2026-12-17:** marking styled text inside the line,
`[text]{warn}`, which collides with output that has brackets; and a caret
line under it, `^^^ warn`, whose labels do not fit. Prose under each variant
replaced both.

## Mockup status

| Status | Means |
|---|---|
| `draft` | Being worked on. Anything may change. |
| `proposed` | Ready for the maintainer's review. |
| `accepted` | The version the code implements. |

Only the maintainer moves a mockup to `accepted`.

## Views

| View | Latest mockup | Status |
|---|---|---|
| [`slim.core`](slim.core/README.md) | [v5](slim.core/mockup.md) | `deprecated` |
| [`slim.minimal`](slim.minimal/README.md) | [v1](slim.minimal/mockup.md) | `deprecated` |
